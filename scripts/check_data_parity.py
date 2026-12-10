"""Compare a Python SDK installed with e2b 2.51.0 against this Go checkout.

Run with that Python SDK's interpreter. --markdown prints the public input inventory.
Go receivers, method parameters and option fields are checked against the Go source.
"""
import argparse
import inspect
import json
import subprocess
import re
from importlib.metadata import version
from pathlib import Path

from agent_sandbox_sdk import _data, _pagination, _recipe
from agent_sandbox_sdk.files import FileContent
from e2b.sandbox_async.commands.command_handle import AsyncCommandHandle
from e2b.sandbox_async.filesystem.filesystem import AsyncFileStreamReader, AsyncWatchHandle
from e2b.sandbox_sync.commands.command_handle import CommandHandle
from e2b.sandbox_sync.filesystem.filesystem import FileStreamReader, WatchHandle, WriteInfo

ROOT = Path(__file__).resolve().parents[1]
FAMILIES = {
    "sandbox": (_data.SandboxData, _data.AsyncSandboxData),
    "commands": (_data.Commands, _data.AsyncCommands),
    "pty": (_data.Pty, _data.AsyncPty),
    "files": (_data.Filesystem, _data.AsyncFilesystem),
    "command_handle": (CommandHandle, AsyncCommandHandle),
    "watch_handle": (WatchHandle, AsyncWatchHandle),
    "file_stream": (FileStreamReader, AsyncFileStreamReader),
    "write_info": (WriteInfo, WriteInfo),
    "paginator": (_pagination.CloudPaginator, _pagination.AsyncCloudPaginator),
    "template": (_recipe.TemplateBuilder, _recipe.TemplateBuilder),
    "recipe": (_recipe.TemplateRecipe, _recipe.TemplateRecipe),
    "file_content": (FileContent, FileContent),
}
TRANSPORT_TIMEOUT = "WithRequestTimeout"
DATA = {}

def methods(family, names, go_methods, **params):
    """List equivalent Go methods and map each Python keyword to a Go input."""
    for name, go_name in zip(names.split(), go_methods.split(), strict=True):
        DATA[f"{family}.{name}"] = (go_name.split("/"), params)

methods("sandbox", "is_running", "Runtime.IsRunning", request_timeout=TRANSPORT_TIMEOUT)
methods("sandbox", "get_host", "Runtime.GetHost", port="port")
methods("sandbox", "upload_url download_url", "Runtime.UploadURL Runtime.DownloadURL",
        path="path", user="FileURLOptions.User", use_signature_expiration="FileURLOptions.SignatureExpirationSeconds")
methods("commands", "list", "Commands.List", request_timeout=TRANSPORT_TIMEOUT)
methods("commands", "kill close_stdin", "Commands.Kill Commands.CloseStdin", pid="pid", request_timeout=TRANSPORT_TIMEOUT)
methods("commands", "send_stdin", "Commands.SendStdin", pid="pid", data="data", request_timeout=TRANSPORT_TIMEOUT)
methods("commands", "run", "Commands.Run", cmd="cmd", background="CommandOptions.Background",
        envs="CommandOptions.Envs", user="CommandOptions.User", cwd="CommandOptions.Cwd", stdin="CommandOptions.Stdin",
        on_stdout="CommandOptions.Stdout", on_stderr="CommandOptions.Stderr", timeout="CommandOptions.Timeout",
        request_timeout="CommandOptions.RequestTimeout")
methods("commands", "connect", "Commands.Connect", pid="pid", timeout="ConnectOptions.Timeout",
        request_timeout="ConnectOptions.RequestTimeout", on_stdout="ConnectOptions.Output → ProcessOutput.Stdout",
        on_stderr="ConnectOptions.Output → ProcessOutput.Stderr")
methods("pty", "create", "PTY.Create", size="size", on_data="PTYOptions.Output", user="PTYOptions.User",
        cwd="PTYOptions.Cwd", envs="PTYOptions.Envs", timeout="PTYOptions.Timeout", request_timeout="PTYOptions.RequestTimeout")
methods("pty", "connect", "PTY.Connect", pid="pid", on_data="ConnectOptions.Output → ProcessOutput.PTY",
        timeout="ConnectOptions.Timeout", request_timeout="ConnectOptions.RequestTimeout")
methods("pty", "resize", "PTY.Resize", pid="pid", size="size", request_timeout=TRANSPORT_TIMEOUT)
methods("pty", "send_stdin", "PTY.SendStdin", pid="pid", data="data", request_timeout=TRANSPORT_TIMEOUT)
methods("pty", "kill", "PTY.Kill", pid="pid", request_timeout=TRANSPORT_TIMEOUT)
methods("files", "read", "Files.Read", path="path",
        format="ReadOptions.Format", user="ReadOptions.User", request_timeout=TRANSPORT_TIMEOUT,
        gzip="ReadOptions.Gzip", stream_idle_timeout="ReadOptions.StreamIdleTimeout")
write_opts = dict(user="WriteOptions.User", request_timeout=TRANSPORT_TIMEOUT, gzip="WriteOptions.Gzip",
                  use_octet_stream="WriteOptions.OctetStream", metadata="WriteOptions.Metadata")
methods("files", "write", "Files.Write", path="path", data="data", **write_opts)
methods("files", "write_files", "Files.WriteFiles", files="files → WriteEntry.Path → WriteEntry.Data", **write_opts)
methods("files", "list", "Files.List", path="path", depth="ListOptions.Depth", user="ListOptions.User", request_timeout=TRANSPORT_TIMEOUT)
methods("files", "exists get_info make_dir remove", "Files.Exists Files.GetInfo Files.MakeDir Files.Remove",
        path="path", user="FileOptions.User", request_timeout=TRANSPORT_TIMEOUT)
methods("files", "rename", "Files.Rename", old_path="oldPath", new_path="newPath", user="FileOptions.User", request_timeout=TRANSPORT_TIMEOUT)
methods("files", "watch_dir", "Files.WatchDir", path="path", user="WatchOptions.User",
        recursive="WatchOptions.Recursive", include_entry="WatchOptions.IncludeEntry", allow_network_mounts="WatchOptions.AllowNetworkMounts",
        request_timeout="WithRequestTimeout/WatchOptions.RequestTimeout", timeout="WatchOptions.Timeout",
        on_event="WatchOptions.OnEvent", on_exit="WatchOptions.OnExit")
methods("command_handle", "disconnect kill", "CommandHandle.Disconnect CommandHandle.Kill")
methods("command_handle", "send_stdin", "CommandHandle.SendStdin", data="data", request_timeout=TRANSPORT_TIMEOUT)
methods("command_handle", "close_stdin", "CommandHandle.CloseStdin", request_timeout=TRANSPORT_TIMEOUT)
methods("command_handle", "wait", "CommandHandle.Wait", on_pty="output → ProcessOutput.PTY",
        on_stdout="output → ProcessOutput.Stdout", on_stderr="output → ProcessOutput.Stderr")
methods("watch_handle", "stop", "WatchHandle.Stop", request_timeout=TRANSPORT_TIMEOUT)
methods("watch_handle", "get_new_events", "WatchHandle.GetNewEvents", request_timeout=TRANSPORT_TIMEOUT)
methods("file_stream", "close aclose", "io.ReadCloser.Close io.ReadCloser.Close")
methods("write_info", "from_dict", "WriteInfoFromMap", payload="payload")
methods("paginator", "next_items", "page.NextPage", request_timeout=TRANSPORT_TIMEOUT, api_headers="headers")
methods("template", "from_image", "FromImage", image="image", username="auth → CreateTemplateRegistryAuthConfig.UserName",
        password="auth → CreateTemplateRegistryAuthConfig.Password")
methods("recipe", "run_cmd", "TemplateBuildConfig.RunCmd", command="value", user="user")
methods("recipe", "set_user", "TemplateBuildConfig.SetUser", user="user")
methods("recipe", "set_workdir", "TemplateBuildConfig.SetWorkdir", workdir="path")
methods("recipe", "set_envs", "TemplateBuildConfig.SetEnvs", envs="values")
methods("recipe", "set_start_cmd", "TemplateBuildConfig.SetStartCmd", start_cmd="start", ready_cmd="ready")
methods("recipe", "set_ready_cmd", "TemplateBuildConfig.SetReadyCmd", ready_cmd="ready")
methods("file_content", "from_path", "FileContent.FromPath", file_path="path", encoding="encoding")
methods("file_content", "from_base64", "FileContent.FromBase64", base64_data="value", encoding="encoding")
methods("file_content", "open", "FileContent.Open", file_path="path")

def python_methods(cls):
    return {name: tuple(p for p in inspect.signature(fun).parameters if p not in ("self", "cls"))
            for name, fun in inspect.getmembers(cls, lambda f: inspect.isfunction(f) or inspect.ismethod(f))
            if not name.startswith("_")}

def go_api():
    proc = subprocess.run(["go", "run", "scripts/data_public_api.go"], cwd=ROOT, check=True, capture_output=True, text=True)
    api = json.loads(proc.stdout)
    functions, fields = api["Functions"], api["Fields"]
    functions["io.ReadCloser.Close"] = []
    return functions, fields

def run(markdown):
    if version("e2b") != "2.51.0":
        raise ValueError("the comparison requires e2b 2.51.0")
    functions, fields = go_api()
    if markdown:
        print("| Python 方法 | 同步实参 | 异步实参 | Go 调用 | 参数映射 |\n| --- | --- | --- | --- | --- |")
    count_sync = count_async = 0
    used_go = set()
    for family, (sync_class, async_class) in FAMILIES.items():
        sync, async_ = python_methods(sync_class), python_methods(async_class)
        count_sync += len(sync)
        count_async += len(async_)
        expected = {name.split(".")[1] for name in DATA if name.startswith(family + ".")}
        assert expected == sync.keys() | async_.keys(), (family, expected ^ (sync.keys() | async_.keys()))
        for name in sorted(expected):
            key = f"{family}.{name}"
            targets, params = DATA[key]
            actual = set(sync.get(name, ())) | set(async_.get(name, ()))
            assert actual == params.keys(), (key, actual ^ params.keys())
            for target in targets:
                assert target in functions, (key, target)
                used_go.add(target)
            for source, dest in params.items():
                for item in re.split(r"/| → ", dest):
                    if item in functions:
                        continue
                    owner, dot, field = item.partition(".")
                    if dot:
                        assert field in fields[owner], (key, source, item)
                    else:
                        assert any(item in functions[t] for t in targets), (key, source, item)
            if markdown:
                inputs = lambda names: ", ".join(names) or "无"
                cols = [key, inputs(sync[name]) if name in sync else "—", inputs(async_[name]) if name in async_ else "—",
                        " / ".join(targets), "，".join(f"{k} → {v}" for k, v in params.items()) or "无"]
                print("| " + " | ".join(cols) + " |")
    core = {key for key in DATA if key.split(".")[0] in ("sandbox", "commands", "pty", "files")}
    receivers = {name.split(".")[0] for name in used_go if "." in name}
    attributes = {"Runtime.EnvdAPIURL", "Runtime.EnvdDirectURL", "Runtime.TrafficAccessToken"}
    formatting = {"Runtime.String", "Runtime.GoString"}
    observed = {name for name in functions if "." in name and name.split(".")[0] in receivers}
    expected = {name for name in used_go if "." in name} | attributes | formatting
    assert observed == expected, ("undeclared/missing exported methods", observed ^ expected)

    # Decode the real declarations, including combined Go fields such as Timeout, RequestTimeout.
    options = {owner for _, params in DATA.values() for expr in params.values()
               for owner, dot, _ in (name.partition(".") for name in re.split(r"/| → ", expr))
               if dot and owner in fields}
    for owner in options:
        mapped = {leaf for _, params in DATA.values() for expr in params.values()
                  for prefix, _, leaf in (path.partition(".") for path in re.split(r"/| → ", expr)) if prefix == owner}
        assert mapped == set(fields[owner]), (owner, mapped ^ set(fields[owner]))
    assert set(fields["PTYSize"]) == {"Rows","Cols"}
    assert set(fields["ReadResult"]) == {"Text","Bytes","Stream"}
    assert set(fields["RunResult"]) == {"Handle"}  # CommandResult is the embedded foreground result.
    # context, options structs and selectable output writers group method arguments in Go.
    for key, (targets, params) in DATA.items():
        for target in targets:
            mapped = {name for expr in params.values() for name in re.split(r"/| → ",expr) if name and name[0].islower() and "." not in name}
            implicit = {"ctx", "options", "opts"}
            assert set(functions[target]) <= mapped | implicit, (key, target, set(functions[target]) - mapped - implicit)
    assert len(core) == 25
    print(f"{len(core)} data operations; {len(DATA)} distinct Python names, {count_sync} sync, {count_async} async; {len(used_go)} distinct mapped Go entries")
    retired = {"Commands.Start","Files.ReadBytes","Files.ReadStream","Files.WatchDirStream","TemplateBuildConfig.RunCmds","DecodeBase64"}
    assert not retired & functions.keys(), retired & functions.keys()

if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--markdown", action="store_true")
    run(parser.parse_args().markdown)
