"""testmcp: a small FastMCP server for trying MCP on Agent Substrate.

It serves MCP over Streamable HTTP at /mcp and a health check at /healthz.
The counter and start time live in process memory, so they show whether an
actor came back from a memory snapshot (state kept) or a cold start (state
reset).
"""

import os
import socket
import threading
import time
from datetime import datetime, timezone
from typing import Any

from fastmcp import FastMCP
from starlette.requests import Request
from starlette.responses import PlainTextResponse

VERSION = "0.1.0"

mcp = FastMCP(
    "testmcp",
    instructions=(
        "Test MCP server. Use echo and add to check connectivity, increment "
        "and get_count to check in-memory state, and server_info to see "
        "which process is answering."
    ),
    version=VERSION,
)

_started_at = time.time()
_count = 0
_count_lock = threading.Lock()


@mcp.tool
def echo(message: str) -> str:
    """Return the message unchanged."""
    return message


@mcp.tool
def add(a: float, b: float) -> float:
    """Add two numbers."""
    return a + b


@mcp.tool
def increment(by: int = 1) -> int:
    """Add `by` to the in-memory counter and return the new value."""
    global _count
    with _count_lock:
        _count += by
        return _count


@mcp.tool
def get_count() -> int:
    """Return the in-memory counter without changing it."""
    with _count_lock:
        return _count


@mcp.tool
def server_info() -> dict[str, Any]:
    """Return the hostname, PID, start time and uptime of this process."""
    return {
        "name": "testmcp",
        "version": VERSION,
        "hostname": socket.gethostname(),
        "pid": os.getpid(),
        "started_at": datetime.fromtimestamp(_started_at, timezone.utc).isoformat(),
        "uptime_seconds": round(time.time() - _started_at, 3),
    }


@mcp.custom_route("/healthz", methods=["GET"])
async def healthz(request: Request) -> PlainTextResponse:
    return PlainTextResponse("ok")


def main() -> None:
    host = os.environ.get("HOST", "0.0.0.0")
    port = int(os.environ.get("PORT", "80"))
    mcp.run(transport="http", host=host, port=port, show_banner=False)


if __name__ == "__main__":
    main()
