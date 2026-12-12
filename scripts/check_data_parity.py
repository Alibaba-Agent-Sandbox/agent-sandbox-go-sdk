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
from agent_sandbox_sdk import EntryInfo, ReadyCmd, WriteInfo as PublicWriteInfo
from agent_sandbox_sdk.files import FileContent
from e2b.sandbox_async.commands.command_handle import AsyncCommandHandle
from e2b.sandbox_async.filesystem.filesystem import AsyncFileStreamReader, AsyncWatchHandle
from e2b.sandbox_sync.commands.command_handle import CommandHandle
from e2b.sandbox_sync.filesystem.filesystem import FileStreamReader, WatchHandle, WriteInfo

ROOT = Path(__file__).resolve().parents[1]
FAMILIES = {
    "sandbox": (_data.SandboxData, _data.AsyncSandboxData),
    "git": (_data.Git, _data.AsyncGit),
    "commands": (_data.Commands, _data.AsyncCommands),
    "pty": (_data.Pty, _data.AsyncPty),
    "files": (_data.Filesystem, _data.AsyncFilesystem),
    "command_handle": (CommandHandle, AsyncCommandHandle),
    "watch_handle": (WatchHandle, AsyncWatchHandle),
    "file_stream": (FileStreamReader, AsyncFileStreamReader),
    "write_info": (PublicWriteInfo, PublicWriteInfo),
    "entry_info": (EntryInfo, EntryInfo),
    "ready_cmd": (ReadyCmd, ReadyCmd),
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

methods("entry_info", "from_dict", "EntryInfoFromMap", payload="payload")
methods("ready_cmd", "get_cmd", "ReadyCmd.GetCmd")
methods("sandbox", "is_running", "Runtime.IsRunning", request_timeout=TRANSPORT_TIMEOUT)
methods("sandbox", "get_mcp_token get_mcp_url", "Runtime.GetMCPToken Runtime.GetMCPURL")
methods("sandbox", "get_metrics", "Sandbox.GetMetrics", start="GetMetricsOptions.Start", end="GetMetricsOptions.End",
        request_timeout="APIParams.RequestTimeout", retries="APIParams.Retries", headers="APIParams.Headers",
        api_headers="APIParams.APIHeaders", api_key="APIParams.APIKey", validate_api_key="APIParams.ValidateAPIKey",
        domain="APIParams.Domain", api_url="APIParams.APIURL", debug="APIParams.Debug", proxy="APIParams.Proxy",
        sandbox_url="APIParams.SandboxURL")
methods("sandbox", "get_host", "Runtime.GetHost", port="port")
methods("sandbox", "upload_url download_url", "Runtime.UploadURL Runtime.DownloadURL",
        path="path", user="FileURLOptions.User", use_signature_expiration="FileURLOptions.SignatureExpirationSeconds")
git_options = dict(envs="GitOptions.Envs", user="GitOptions.User", cwd="GitOptions.Cwd",
                   timeout="GitOptions.Timeout", request_timeout="GitOptions.RequestTimeout")
methods("git", "clone", "Git.Clone", url="urlString", path="GitCloneOptions.Path", branch="GitCloneOptions.Branch",
        depth="GitCloneOptions.Depth", username="GitCloneOptions.Username", password="GitCloneOptions.Password",
        dangerously_store_credentials="GitCloneOptions.DangerouslyStoreCredentials", **git_options)
methods("git", "init", "Git.Init", path="path", bare="GitInitOptions.Bare",
        initial_branch="GitInitOptions.InitialBranch", **git_options)
methods("git", "remote_add", "Git.RemoteAdd", path="path", name="name", url="urlString",
        fetch="GitRemoteAddOptions.Fetch", overwrite="GitRemoteAddOptions.Overwrite", **git_options)
methods("git", "remote_get", "Git.RemoteGet", path="path", name="name", **git_options)
methods("git", "status branches", "Git.Status Git.Branches", path="path", **git_options)
methods("git", "create_branch checkout_branch", "Git.CreateBranch Git.CheckoutBranch", path="path",
        branch="branch", **git_options)
methods("git", "delete_branch", "Git.DeleteBranch", path="path", branch="branch",
        force="GitDeleteBranchOptions.Force", **git_options)
methods("git", "add", "Git.Add", path="path", files="GitAddOptions.Files", all="GitAddOptions.All", **git_options)
methods("git", "commit", "Git.Commit", path="path", message="message", author_name="GitCommitOptions.AuthorName",
        author_email="GitCommitOptions.AuthorEmail", allow_empty="GitCommitOptions.AllowEmpty", **git_options)
methods("git", "reset", "Git.Reset", path="path", mode="GitResetOptions.Mode", target="GitResetOptions.Target",
        paths="GitResetOptions.Paths", **git_options)
methods("git", "restore", "Git.Restore", path="path", paths="paths", staged="GitRestoreOptions.Staged",
        worktree="GitRestoreOptions.Worktree", source="GitRestoreOptions.Source", **git_options)
methods("git", "push", "Git.Push", path="path", remote="GitPushOptions.Remote", branch="GitPushOptions.Branch",
        set_upstream="GitPushOptions.SetUpstream", username="GitPushOptions.Username", password="GitPushOptions.Password", **git_options)
methods("git", "pull", "Git.Pull", path="path", remote="GitPullOptions.Remote", branch="GitPullOptions.Branch",
        username="GitPullOptions.Username", password="GitPullOptions.Password", **git_options)
methods("git", "set_config", "Git.SetConfig", key="key", value="value", scope="GitConfigOptions.Scope",
        path="GitConfigOptions.Path", **git_options)
methods("git", "get_config", "Git.GetConfig", key="key", scope="GitConfigOptions.Scope",
        path="GitConfigOptions.Path", **git_options)
methods("git", "configure_user", "Git.ConfigureUser", name="name", email="email", scope="GitConfigOptions.Scope",
        path="GitConfigOptions.Path", **git_options)
methods("git", "dangerously_authenticate", "Git.DangerouslyAuthenticate", username="username", password="password",
        host="GitAuthenticateOptions.Host", protocol="GitAuthenticateOptions.Protocol", **git_options)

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
methods("template", "from_debian_image from_ubuntu_image from_fedora_image from_alpine_image from_arch_image from_node_image from_bun_image",
        "FromDebianImage FromUbuntuImage FromFedoraImage FromAlpineImage FromArchImage FromNodeImage FromBunImage", variant="variant")
methods("template", "from_python_image", "FromPythonImage", version="version")
methods("template", "from_base_image", "FromBaseImage")
methods("template", "from_template", "FromTemplate", template="template")
methods("template", "from_dockerfile", "FromDockerfile", dockerfile_content_or_path="contentOrPath")
methods("template", "from_aws_registry", "FromAWSRegistry", image="image", access_key_id="accessKeyID",
        secret_access_key="secretAccessKey", region="region")
methods("template", "from_gcp_registry", "FromGCPRegistry", image="image", service_account_json="serviceAccountJSON")
for key, (targets, _) in DATA.items():
    if key.startswith("template.from_"):
        targets.append("RecipeBuilder." + targets[0])
methods("template", "skip_cache", "RecipeBuilder.SkipCache")
methods("recipe", "skip_cache", "TemplateBuildConfig.SkipCache")
methods("recipe", "copy", "TemplateBuildConfig.CopyFiles", src="src", dest="dest", force_upload="RecipeCopyOptions.ForceUpload",
        user="RecipeCopyOptions.User", mode="RecipeCopyOptions.Mode", resolve_symlinks="RecipeCopyOptions.ResolveSymlinks", gzip="RecipeCopyOptions.Gzip")
methods("recipe", "copy_items", "TemplateBuildConfig.CopyItems", items="items → RecipeCopyItem.Src → RecipeCopyItem.Dest")
methods("recipe", "add_mcp_server", "TemplateBuildConfig.AddMCPServer", servers="servers")
methods("recipe", "beta_dev_container_prebuild beta_set_dev_container_start",
        "TemplateBuildConfig.BetaDevContainerPrebuild TemplateBuildConfig.BetaSetDevContainerStart", devcontainer_directory="directory")
methods("template", "to_json to_dockerfile", "TemplateBuildConfig.ToJSON TemplateBuildConfig.ToDockerfile",
        template="TemplateBuildConfig (receiver)")
methods("recipe", "remove", "TemplateBuildConfig.Remove", path="path", force="RecipeRemoveOptions.Force",
        recursive="RecipeRemoveOptions.Recursive", user="RecipeRemoveOptions.User")
methods("recipe", "rename make_symlink", "TemplateBuildConfig.Rename TemplateBuildConfig.MakeSymlink",
        src="src", dest="dest", force="RecipeForceOptions.Force", user="RecipeForceOptions.User")
methods("recipe", "make_dir", "TemplateBuildConfig.MakeDir", path="path", mode="RecipeDirectoryOptions.Mode",
        user="RecipeDirectoryOptions.User")
methods("recipe", "pip_install", "TemplateBuildConfig.PipInstall", packages="PipInstallOptions.Packages", g="PipInstallOptions.Global")
methods("recipe", "npm_install bun_install", "TemplateBuildConfig.NPMInstall TemplateBuildConfig.BunInstall",
        packages="PackageInstallOptions.Packages", g="PackageInstallOptions.Global", dev="PackageInstallOptions.Dev")
methods("recipe", "apt_install", "TemplateBuildConfig.APTInstall", packages="packages",
        no_install_recommends="APTInstallOptions.NoInstallRecommends", fix_missing="APTInstallOptions.FixMissing")
methods("recipe", "git_clone", "TemplateBuildConfig.GitClone", url="url", path="RecipeGitCloneOptions.Path",
        branch="RecipeGitCloneOptions.Branch", depth="RecipeGitCloneOptions.Depth", user="RecipeGitCloneOptions.User")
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
    """Expand the keys accepted through an annotated E2B TypedDict."""
    from typing import get_args, get_type_hints

    result = {}
    for name, fun in inspect.getmembers(cls, lambda f: inspect.isfunction(f) or inspect.ismethod(f)):
        if name.startswith("_"):
            continue
        keys = []
        for param in inspect.signature(fun).parameters.values():
            if param.name in ("self", "cls"):
                continue
            if param.kind is inspect.Parameter.VAR_KEYWORD and name == "get_metrics":
                unpacked, = get_args(get_type_hints(inspect.unwrap(fun), include_extras=True)[param.name])
                keys.extend(unpacked.__annotations__)
            else:
                keys.append(param.name)
        result[name] = tuple(keys)
    return result


def go_api():
    proc = subprocess.run(["go", "run", "scripts/data_public_api.go"], cwd=ROOT, check=True, capture_output=True, text=True)
    api = json.loads(proc.stdout)
    functions, fields = api["Functions"], api["Fields"]
    functions["io.ReadCloser.Close"] = []
    return functions, fields

def check_client_options(functions, fields):
    """Check declared Python signatures and unpack both public E2B option types."""
    from typing import get_args, get_type_hints
    import agent_sandbox_sdk as sdk
    import e2b
    import httpx

    mapping = {
        "ConnectionConfig": {
            "get_api_params": ("ConnectionConfig.GetAPIParams", ("o",)),
            "get_host": ("ConnectionConfig.GetHost", ("sandboxID", "sandboxDomain", "port")),
            "get_sandbox_url": ("ConnectionConfig.GetSandboxURL", ("sandboxID", "sandboxDomain")),
            "get_sandbox_direct_url": ("ConnectionConfig.GetSandboxDirectURL", ("sandboxID", "sandboxDomain")),
            "get_request_timeout": ("ConnectionConfig.GetRequestTimeout", ("override",)),
            "set_integration": ("SetIntegration", ("integration",)),
        },
        "VolumeConnectionConfig": {
            "get_api_params": ("VolumeConnectionConfig.GetAPIParams", ("o",)),
            "get_request_timeout": ("VolumeConnectionConfig.GetRequestTimeout", ("override",)),
        },
        "ApiClient": {
            "get_httpx_client": ("APIClient.GetHTTPClient", ()),
            "get_async_httpx_client": ("APIClient.GetHTTPClient", ()),
            "set_httpx_client": ("APIClient.SetHTTPClient", ("client",)),
            "set_async_httpx_client": ("APIClient.SetHTTPClient", ("client",)),
            "with_headers": ("APIClient.WithHeaders", ("headers",)),
            "with_cookies": ("APIClient.WithCookies", ("cookies",)),
            "with_timeout": ("APIClient.WithTimeout", ("timeout",)),
        },
    }
    from e2b.api import ProxyConfig as UpstreamProxy
    from e2b.connection_config import ApiParams as UpstreamAPIParams
    assert set(get_args(get_type_hints(UpstreamAPIParams)["proxy"])) == {str, httpx.URL, httpx.Proxy, type(None)}, "E2B proxy input types"
    proxy_fields = {name.capitalize() if name != "url" else "URL" for name in UpstreamProxy._fields}
    assert set(fields["ProxyConfig"]) == proxy_fields, ("ProxyConfig", proxy_fields ^ set(fields["ProxyConfig"]))
    assert functions.get("ProxyURL") == ["address"], ("ProxyURL", "simple URL constructor")
    names = {"request_timeout": "RequestTimeout", "retries": "Retries", "headers": "Headers",
             "api_headers": "APIHeaders", "api_key": "APIKey", "validate_api_key": "ValidateAPIKey",
             "domain": "Domain", "api_url": "APIURL", "debug": "Debug", "proxy": "Proxy",
             "sandbox_url": "SandboxURL", "token": "Token", "logger": "Logger"}
    for owner, methods_ in mapping.items():
        def public_methods(module):
            return {key for key, value in inspect.getmembers(getattr(module, owner))
                    if not key.startswith("_") and (inspect.isfunction(value) or inspect.ismethod(value))}
        assert public_methods(e2b) == set(methods_), (owner, "pinned upstream methods")
        lifecycle = {"close", "aclose"} if owner == "ApiClient" else set()
        assert public_methods(sdk) == set(methods_) | lifecycle, (owner, "installed Python methods")
        receiver = "APIClient" if owner == "ApiClient" else owner
        go_methods = {name for name in functions if name.startswith(receiver + ".")}
        expected = {target for target, _ in methods_.values() if "." in target}
        if owner == "ConnectionConfig":
            expected.add("ConnectionConfig.SandboxHeaders")  # Read-only property in Python.
            expected.update({"ConnectionConfig.String", "ConnectionConfig.GoString"})  # Redacted fmt output.
        assert go_methods == expected, (owner, go_methods ^ expected)
        for name, (target, go_parameters) in methods_.items():
            label = f"{owner}.{name}"
            upstream = getattr(getattr(e2b, owner), name)
            public = getattr(getattr(sdk, owner), name)
            signature = lambda method: [(p.name, p.kind, p.default) for p in inspect.signature(method).parameters.values()]
            assert signature(upstream) == signature(public), (label, "Python parameters/kinds/defaults")
            up = get_type_hints(upstream, include_extras=True)
            installed = get_type_hints(public, include_extras=True)
            assert {k:v for k,v in up.items() if k != "return"} == {
                k:v for k,v in installed.items() if k != "return"}, (label, "Python parameter types")
            if name in {"get_httpx_client", "get_async_httpx_client"}:
                assert up["return"] == installed["return"], (label, "HTTPX client type")
            assert target in functions and tuple(functions[target] or ()) == go_parameters, (label, target)
            if name == "get_api_params":
                schema, = get_args(up["opts"])
                bound_schema, = get_args(installed["opts"])
                keys = get_type_hints(schema, include_extras=True)
                assert keys == get_type_hints(bound_schema, include_extras=True), (label, "Python option fields")
                options = "APIParams" if owner == "ConnectionConfig" else "VolumeAPIParams"
                expected = {names[key] for key in keys}
                assert expected == set(fields[options]), (label, options, expected ^ set(fields[options]))
                # E2B combines the two aliases into headers and returns its construction-time logger.
                result = "Resolved" + options
                resolved = {names[key] for key in keys if key != "api_headers"} | {"Logger"}
                assert resolved == set(fields[result]), (label, result, resolved ^ set(fields[result]))


def run(markdown):
    if version("e2b") != "2.51.0":
        raise ValueError("the comparison requires e2b 2.51.0")
    functions, fields = go_api()
    check_client_options(functions, fields)
    import agent_sandbox_sdk as sdk
    from agent_sandbox_sdk.client import _SandboxHandle
    call_options = {
        "api_url": "APIURL", "sandbox_endpoint": "SandboxEndpoint", "domain": "Domain", "sandbox_url": "SandboxURL",
        "credential": "Credential", "api_key": "APIKey", "api_key_team_id": "APIKeyTeamID",
        "request_timeout": "RequestTimeout", "api_headers": "APIHeaders", "proxy": "Proxy",
        "retries": "Retries", "logger": "Logger", "debug": "Debug",
    }
    for owner, target in ((sdk.AgentSandbox, "Client.WithOptions"), (_SandboxHandle, "Sandbox.WithOptions")):
        assert set(inspect.signature(owner.with_options).parameters) - {"self"} == call_options.keys()
        assert functions[target] == ["o"] and set(fields["CallOptions"]) == set(call_options.values())
    helpers = {
        "default_build_logger": ("DefaultBuildLogger", ("min_level",), ("minLevel",)),
        "get_signature": ("GetSignature", ("path","operation","user","envd_access_token","expiration_in_seconds"), ("path","operation","user","envdAccessToken","expirationInSeconds")),
        "wait_for_port": ("WaitForPort", ("port",), ("port",)),
        "wait_for_file": ("WaitForFile", ("filename",), ("filename",)),
        "wait_for_process": ("WaitForProcess", ("process_name",), ("processName",)),
        "wait_for_timeout": ("WaitForTimeout", ("timeout",), ("milliseconds",)),
        "wait_for_url": ("WaitForURL", ("url","status_code"), ("address","statusCode")),
    }
    for name, (go_name, source, target) in helpers.items():
        assert tuple(inspect.signature(getattr(sdk, name)).parameters) == source, name
        assert tuple(functions[go_name]) == target, go_name
    assert tuple(inspect.signature(_recipe.TemplateBuilder).parameters) == ("file_context_path", "file_ignore_patterns")
    assert set(fields["RecipeOptions"]) == {"FileContextPath", "FileIgnorePatterns"}
    assert list(inspect.signature(sdk.Secret.fill).parameters) == ["secret"]
    assert list(inspect.signature(sdk.Secret.iam_token).parameters) == ["audience", "token_type"]
    assert functions["secretHelpers.Fill"] == ["name"] and functions["secretHelpers.IAMToken"] == ["audience", "tokenType"]
    assert set(fields["SandboxIAMToken"]) == {"Audience", "TokenType"}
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
                    if item.endswith(" (receiver)"):
                        assert all(t.split(".")[0] == item.removesuffix(" (receiver)") for t in targets), (key, source, item)
                        continue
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
    progress = {"stdout": "Stdout", "stderr": "Stderr", "exit_code": "ExitCode", "error": "Error"}
    assert all(isinstance(getattr(AsyncCommandHandle, attr), property) for attr in progress)
    assert set(fields["CommandProgress"]) == set(progress.values())
    assert functions["CommandHandle.Progress"] == []
    attributes = {"Runtime.EnvdAPIURL", "Runtime.EnvdDirectURL", "Runtime.TrafficAccessToken", "CommandHandle.Progress"}
    formatting = {"Runtime.String", "Runtime.GoString"}
    observed = {name for name in functions if "." in name and name.split(".")[0] in receivers}
    expected = {name for name in used_go if "." in name} | attributes | formatting
    # Go struct literals retain their source compatibility. These methods
    # encode the same explicit-empty/source-image choices as the Python dict.
    assert functions["EmptyTemplateBuildConfig"] == []
    expected.update({"TemplateBuildConfig.WithImage", "TemplateBuildConfig.MarshalJSON", "TemplateBuildConfig.UnmarshalJSON"})
    # Sandbox also owns bound control methods covered by the control parity check.
    bound_controls = {"Sandbox." + f.split(".")[1] for f in functions if f.startswith("SandboxService.")}
    expected.update(observed & bound_controls)
    expected.update({"Sandbox.String", "Sandbox.GoString", "Sandbox.SandboxDomain", "Sandbox.ConnectionConfig", "Sandbox.WithOptions"})
    assert not functions["Sandbox.ConnectionConfig"], "bound configuration takes no arguments"
    for owner in (_data.SandboxData, _data.AsyncSandboxData):
        prop = inspect.getattr_static(owner, "connection_config")
        assert isinstance(prop, property) and prop.fget.__annotations__["return"] is _data.ConnectionConfig
    assert functions["SandboxService.GetMetrics"] == ["ctx", "sandboxID", "options"]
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
    assert len(core) == 28
    print(f"{len(core)} data operations; {len(DATA)} distinct Python names, {count_sync} sync, {count_async} async; {len(used_go)} distinct mapped Go entries")
    retired = {"Commands.Start","Files.ReadBytes","Files.ReadStream","Files.WatchDirStream","TemplateBuildConfig.RunCmds","DecodeBase64"}
    assert not retired & functions.keys(), retired & functions.keys()

if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--markdown", action="store_true")
    run(parser.parse_args().markdown)
