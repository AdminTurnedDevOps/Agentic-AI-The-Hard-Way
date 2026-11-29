import os
import socket
import subprocess
import sys
import time
import urllib.error
import urllib.request
from collections.abc import Iterator
from pathlib import Path

import pytest
from fastmcp import Client

import server

ROOT = Path(__file__).resolve().parent.parent


async def test_tools_listed() -> None:
    async with Client(server.mcp) as c:
        names = {t.name for t in await c.list_tools()}
    assert names == {"echo", "add", "increment", "get_count", "server_info"}


@pytest.mark.parametrize(
    ("tool", "args", "want"),
    [
        ("echo", {"message": "hello"}, "hello"),
        ("add", {"a": 2, "b": 3.5}, 5.5),
        ("add", {"a": -1, "b": 1}, 0),
    ],
)
async def test_stateless_tools(tool: str, args: dict[str, object], want: object) -> None:
    async with Client(server.mcp) as c:
        result = await c.call_tool(tool, args)
    assert result.data == want


async def test_counter_keeps_state() -> None:
    async with Client(server.mcp) as c:
        start = (await c.call_tool("get_count", {})).data
        assert (await c.call_tool("increment", {})).data == start + 1
        assert (await c.call_tool("increment", {"by": 5})).data == start + 6
        assert (await c.call_tool("get_count", {})).data == start + 6


async def test_server_info() -> None:
    async with Client(server.mcp) as c:
        info = (await c.call_tool("server_info", {})).data
    assert info["pid"] == os.getpid()
    assert info["version"] == server.VERSION
    assert info["uptime_seconds"] >= 0


def _free_port() -> int:
    with socket.socket() as s:
        s.bind(("127.0.0.1", 0))
        port: int = s.getsockname()[1]
        return port


@pytest.fixture
def http_server() -> Iterator[str]:
    port = _free_port()
    env = {**os.environ, "HOST": "127.0.0.1", "PORT": str(port)}
    proc = subprocess.Popen([sys.executable, "server.py"], cwd=ROOT, env=env)
    base = f"http://127.0.0.1:{port}"
    try:
        deadline = time.monotonic() + 15
        while True:
            if proc.poll() is not None:
                raise RuntimeError(f"server exited with code {proc.returncode}")
            try:
                with urllib.request.urlopen(f"{base}/healthz", timeout=1):
                    break
            except (urllib.error.URLError, ConnectionError):
                if time.monotonic() > deadline:
                    raise TimeoutError("server did not become healthy")
                time.sleep(0.1)
        yield base
    finally:
        proc.terminate()
        proc.wait(timeout=10)


def test_healthz(http_server: str) -> None:
    with urllib.request.urlopen(f"{http_server}/healthz", timeout=5) as resp:
        assert resp.status == 200
        assert resp.read() == b"ok"


async def test_streamable_http(http_server: str) -> None:
    async with Client(f"{http_server}/mcp") as c:
        assert (await c.call_tool("echo", {"message": "over http"})).data == "over http"
        assert (await c.call_tool("increment", {"by": 2})).data == 2
