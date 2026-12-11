"""Build the preview wire projection from the Go public contract and pinned, Apache-2.0 wire fixtures.

Run ``python3 internal/native/generate.py [--check] [pinned-python-checkout]`` in the module.
The Go SDK contains the compiled projection and never invokes Python at runtime.
"""
import argparse
import ast
import csv
import io
import hashlib
import json
import pathlib
import sys
import urllib.request

# Use the same preview operation selection for the exported API and its native adapter.
sys.dont_write_bytecode = True
sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[2] / 'scripts'))
from generate_controls import SCHEMAS as public_defs, deref, ops as public_operations

REVISION = 'eb8b91d83bb13b9bb338878b78d9bc262ab5349d'
HASHES = {
    '_native_schema.py': '354e87f7658f9272b246814706833393883c0c27667e117517ab3ef065a94bbe',
    '_native_template_schema.py': 'e9fead5c15171849fa04bfa5c253ac548cd660a2c93943965788577a250d4e1e',
    'control_routes.tsv': '87656031eb89044559fb3bbbce8f47099cc9943715290c6ac71e489af778601f',
    'control_results.json': '116edd42c8e92cdc6bde587f73ce8b7a47b7d432d7938770a3bf3704d276d24a',
}


parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('checkout', type=pathlib.Path, nargs='?', help='read the pinned wire fixtures locally')
parser.add_argument('--check', action='store_true', help='compare outputs without writing files')
args = parser.parse_args()


def emit(path, value):
    if args.check:
        if not path.is_file() or path.read_bytes() != value.encode('utf-8'):
            raise SystemExit(f'stale generated file: {path.name}')
    else:
        path.write_bytes(value.encode('utf-8'))


def read_source(path):
    filename = path.rsplit('/', 1)[-1]
    if args.checkout is not None:
        data = (args.checkout / path).read_bytes()
    else:
        url = f'https://raw.githubusercontent.com/Alibaba-Agent-Sandbox/agent-sandbox-python-sdk/{REVISION}/{path}'
        with urllib.request.urlopen(url, timeout=30) as response:
            data = response.read()
    if hashlib.sha256(data).hexdigest() != HASHES[filename]:
        raise ValueError(f'unexpected source digest for {filename}')
    return data


def read_tables(filename):
    data = read_source('src/agent_sandbox_sdk/' + filename)
    tables = {}
    for node in ast.parse(data).body:
        if isinstance(node, ast.Assign) and node.targets[0].id in ('OPERATIONS', 'SCHEMAS', 'NATIVE_INPUT_OVERRIDES'):
            tables[node.targets[0].id] = ast.literal_eval(node.value)
    return tables['OPERATIONS'], tables['SCHEMAS'], tables.get('NATIVE_INPUT_OVERRIDES', {})


native_ops, native_defs, input_overrides = read_tables('_native_schema.py')
extra_ops, extra_defs, _ = read_tables('_native_template_schema.py')
native_ops.update(extra_ops)
native_defs.update(extra_defs)
# Both template write operations document null as a supported vpcBindings value.
for name in ("CreateTemplateRuntimeConfig", "PublicUpdateTemplateRuntimeConfig"):
    properties = native_defs[name]["properties"]
    properties["vpcBindings"] = {"anyOf": [properties["vpcBindings"], {"type": "null"}]}


def flatten(shape):
    """Public property names and nullability used for the legacy response projection."""
    if shape.get('nullable'):
        node = flatten({k: v for k, v in shape.items() if k != 'nullable'})
        node['nullable'] = True
        return node
    if '$ref' in shape:
        name = shape['$ref'].split('/')[-1]
        used.setdefault(name, None)
        return {'ref': name}
    if 'allOf' in shape:
        ref = next((s for s in shape['allOf'] if '$ref' in s), None)
        if ref:
            node = flatten(ref)
            identities = [field for s in shape['allOf'] for field in s.get('required', [])]
            if identities:
                node['identities'] = identities
            return node
    if 'anyOf' in shape:
        choices = shape['anyOf']
        shape = next(s for s in choices if s.get('type') != 'null')
        node = flatten(shape)
        if any(s.get('type') == 'null' for s in choices):
            node['nullable'] = True
        return node
    node = {'type': shape.get('type', '')}
    if 'properties' in shape:
        node['fields'] = {name: flatten(s) for name, s in shape['properties'].items() if not s.get('writeOnly')}
    if 'items' in shape:
        node['items'] = flatten(shape['items'])
    return node


used = {}
ops = {}
for public_action, _, method, _, _, fields, _, _, responses in public_operations():
    action = {'GetTeamQuota': 'DescribeQuota', 'UpdateTeamQuota': 'UpdateQuota',
              'DeleteTeamQuota': 'DeleteQuota'}.get(public_action, public_action)
    if action not in native_ops:
        continue
    current = native_ops[action]
    op = {'action': action, 'method': current['method'], 'path': current['path'],
          'locations': {name: loc for loc, name, schema, req in current['parameters'].values()},
          'statuses': sorted(current['responses']),
          'receiptCode': current.get('success_code', '')}
    envelope = next(iter(current['responses'].values()))[1].get('properties', {})
    # Deployed DeleteTemplate responses also carry these service acknowledgment fields.
    for field in ['success', 'httpStatusCode']:
        if field in envelope or action == 'DeleteTemplate':
            op[field] = True
    response = next(iter(responses.values()))
    if method == 'List':
        op['items'], = (key for key, field in deref(response)['properties'].items()
                        if field.get('type') == 'array')
    if action not in extra_ops:
        op['response'] = flatten(response)
    ops[public_action] = op

while any(s is None for s in used.values()):
    for key in list(used):
        if used[key] is None:
            used[key] = flatten(public_defs[key])

out = pathlib.Path(__file__).with_name('contract.json')
def json_rows(rows, indent):
    return ',\n'.join(f'{indent}{json.dumps(key)}: {json.dumps(shape, sort_keys=True)}'
                      for key, shape in sorted(rows.items()))


emit(out, '{\n  "operations": {\n' + json_rows(ops, '    ') +
     '\n  },\n  "schemas": {\n' + json_rows(used, '    ') + '\n  }\n}\n')


# Validate the real service message before applying the public projection. An
# omitted native field stays omitted; fields declared with a different type
# cannot turn into a plausible public value.
defs = {}


def references(value, is_input=False):
    if isinstance(value, list):
        return [references(v, is_input) for v in value]
    if not isinstance(value, dict):
        return value
    if '$ref' in value:
        original = value['$ref'].split('/')[-1]
        override = is_input and original in input_overrides
        name = 'input_' + original if override else original
        if name not in defs:
            defs[name] = {}
            source = input_overrides[original] if override else native_defs[original]
            defs[name] = references(source, override)
        return {'$ref': '#/$defs/' + name}
    result = {k: references(v, is_input) for k, v in value.items()}
    # JSON Schema treats OpenAPI integer formats as annotations. Constrain
    # the native integer after SDK conversions such as quota CPU -> cpuCores.
    bits = {"int32": 32, "int64": 64}.get(value.get("format"))
    if is_input and bits:
        result["minimum"], result["maximum"] = -(2 ** (bits - 1)), 2 ** (bits - 1) - 1
    return result


for op in ops.values():
    wire = native_ops[op['action']]
    if wire['body'] is not None:
        defs['body_' + op['action']] = references(wire['body'], is_input=True)
    for status, (_, schema) in wire['responses'].items():
        defs['res_' + op['action'] + '_' + str(status)] = references(schema)

wirefile = out.with_name('schemas.json')
wire_rows = (f'{json.dumps(name)}:{json.dumps(shape, separators=(",", ":"), sort_keys=True)}'
             for name, shape in sorted(defs.items()))
emit(wirefile, '{"$defs":{\n' + ',\n'.join(wire_rows) + '\n}}\n')


# Independent request/response fixtures maintained as examples for the Python
# preview. Convert public argument/field names only; preserve native HTTP data.
def camel(name):
    first, *rest = name.split('_')
    return first + ''.join(x[:1].upper() + x[1:] for x in rest)


def canonical(value):
    if isinstance(value, dict):
        return {camel(k): canonical(v) for k, v in value.items()}
    if isinstance(value, list):
        return [canonical(v) for v in value]
    return value


results = json.loads(read_source('tests/fixtures/control_results.json'))
routes = []
native_actions = {op['action'] for op in ops.values()}
for row in csv.DictReader(io.StringIO(read_source('tests/fixtures/control_routes.tsv').decode()), delimiter='\t'):
    if row['service'] != 'native' or row['action'] not in native_actions:
        continue
    example = results[row['response']]
    parts = row['resource_method'].split('.')
    routes.append({
        'service': 'APIKey' if parts[0] == 'ApiKey' else parts[0],
        'method': ''.join(x.capitalize() for x in parts[1].split('_')),
        'action': row['action'], 'args': canonical(json.loads(row['arguments'])),
        'verb': row['verb'], 'path': '/pop/2026-08-20/' + row['path'],
        'query': json.loads(row['query']),
        'body': None if row['body'] == '-' else json.loads(row['body']),
        'status': int(row['status']), 'payload': example['payload'],
        'expect': {'.'.join(camel(part) for part in name.split('.')): value
                   for name, value in example['fields'].items()},
    })

testfile = out.parent / 'testdata' / 'routes.json'
tested = [case['action'] for case in routes]
if set(tested) != native_actions or len(tested) != len(native_actions):
    raise ValueError(f'missing, extra or duplicate native examples: {set(tested) ^ native_actions}')
emit(testfile, '[\n' + ',\n'.join('  ' + json.dumps(r, sort_keys=True) for r in routes) + '\n]\n')
