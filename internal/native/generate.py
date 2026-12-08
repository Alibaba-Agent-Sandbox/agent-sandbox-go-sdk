"""Build the preview wire projection from the pinned Apache-2.0 Python SDK.

Run ``python3 internal/native/generate.py [python-sdk-checkout]`` in the module.
The Go SDK contains the compiled projection and never invokes Python at runtime.
"""
import ast
import csv
import io
import hashlib
import json
import pathlib
import sys
import urllib.request

REVISION = 'e88cedb8aef49f66cf444c38732d7c4c494ef46b'
HASHES = {
    '_native_schema.py': '65f43a1704cfb57777767543a182bcc7f536663377bcfe2b1e4cf08e72f89f27',
    '_native_template_schema.py': 'a081e44e3931a8230a9d60ae6ca79166223558bf2a6aa5dd90661fc0e0da03e2',
    'control_routes.tsv': '2c2d5fddd06c27d02b2458c6ba25684872488696227b42eccdf68220c9a4972d',
    'control_results.json': '56d8f6650c6428386179fde3d233f080cc34d8b1b93d6e015074de4f37bb0518',
    '_schema_data.py': 'ab1e0043fc05b13ce4172b7d0379791512b0a6262a198c0042f62190a0deed88',
}


def read_source(path):
    filename = path.rsplit('/', 1)[-1]
    if len(sys.argv) > 1:
        data = (pathlib.Path(sys.argv[1]) / path).read_bytes()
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
public_ops, public_schemas, _ = read_tables('_schema_data.py')
public_defs = public_schemas['Target']


def flatten(shape):
    """Public property names and nullability used for the legacy response projection."""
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
for public_action, spec in public_ops.items():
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
    for field in ['success', 'httpStatusCode']:
        if field in envelope:
            op[field] = True
    if 'items' in spec:
        op['items'] = {'api_keys': 'apiKeys', 'template_caches': 'templateCaches', 'warm_pools': 'warmPools'}.get(spec['items'], spec['items'])
    if action not in extra_ops:
        op['response'] = flatten(next(iter(spec['responses'].values()))[1])
    ops[public_action] = op

while any(s is None for s in used.values()):
    for key in list(used):
        if used[key] is None:
            used[key] = flatten(public_defs[key])

assert len(ops) == 38
out = pathlib.Path(__file__).with_name('contract.json')
with out.open('w') as file:
    # Keep each operation or model on one line for a readable generated diff.
    file.write('{\n  "operations": {\n')
    for i, (key, op) in enumerate(sorted(ops.items())):
        file.write(f'    {json.dumps(key)}: {json.dumps(op, sort_keys=True)}' + (',' if i+1 < len(ops) else '') + '\n')
    file.write('  },\n  "schemas": {\n')
    for i, (key, schema) in enumerate(sorted(used.items())):
        file.write(f'    {json.dumps(key)}: {json.dumps(schema, sort_keys=True)}' + (',' if i+1 < len(used) else '') + '\n')
    file.write('  }\n}\n')


# Validate the real service message before applying the public projection. An
# omitted native field stays omitted; fields declared with a different type
# cannot turn into a plausible public value.
input_names = set(input_overrides)
observations = ('ready', 'preparing', 'releasing', 'capacityObservedTime', 'currentError')
pool = native_defs['PublicWarmPool']
pool_props = pool['properties']
public_pool = {**pool, 'properties': {**pool_props, **{
    k: {'anyOf': [pool_props[k], {'type': 'null'}]} for k in observations
}}}


def references(value, direction):
    if isinstance(value, list):
        return [references(v, direction) for v in value]
    if not isinstance(value, dict):
        return value
    if '$ref' in value:
        original = value['$ref'].split('/')[-1]
        prefix = 'input_' if direction == 'input' and original in input_names else ''
        if direction == 'output' and original == 'PublicWarmPool':
            prefix = 'output_'
        return {'$ref': '#/$defs/' + prefix + original}
    return {k: references(v, direction) for k, v in value.items()}


defs = {k: references(v, '') for k, v in native_defs.items()}
defs.update({'input_' + k: references(v, 'input') for k, v in input_overrides.items()})
defs['output_PublicWarmPool'] = references(public_pool, 'output')
for public, op in ops.items():
    wire = native_ops[op['action']]
    if wire['body'] is not None:
        defs['body_' + op['action']] = references(wire['body'], 'input')
    for status, (_, schema) in wire['responses'].items():
        defs['res_' + op['action'] + '_' + str(status)] = references(schema, 'output')

wirefile = out.with_name('schemas.json')
with wirefile.open('w') as file:
    file.write('{"$defs":{\n')
    for i, (name, shape) in enumerate(sorted(defs.items())):
        file.write(f'{json.dumps(name)}:{json.dumps(shape, separators=(",", ":"), sort_keys=True)}' +
                   (',' if i+1 < len(defs) else '') + '\n')
    file.write('}}\n')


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
for row in csv.DictReader(io.StringIO(read_source('tests/fixtures/control_routes.tsv').decode()), delimiter='\t'):
    if row['service'] != 'native':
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
testfile.parent.mkdir(exist_ok=True)
with testfile.open('w') as file:
    file.write('[\n' + ',\n'.join('  ' + json.dumps(r, sort_keys=True) for r in routes) + '\n]\n')
