#!/usr/bin/env bash
# Runs the image, waits for its Docker health check, then calls a tool over
# Streamable HTTP. Usage: ./smoke-test.sh IMAGE
set -euo pipefail

image="${1:?usage: $0 IMAGE}"
name="testmcp-smoke-$$"
here="$(cd "$(dirname "$0")" && pwd)"

docker run -d --name "$name" -p 127.0.0.1::80 "$image" >/dev/null
trap 'docker rm -f "$name" >/dev/null' EXIT

# Poll the container's health check status for up to 60s.
status=""
for _ in $(seq 1 60); do
  status="$(docker inspect -f '{{.State.Health.Status}}' "$name")"
  [[ "$status" == "healthy" ]] && break
  if [[ "$(docker inspect -f '{{.State.Running}}' "$name")" != "true" ]]; then
    docker logs "$name"
    echo "container exited" >&2
    exit 1
  fi
  sleep 1
done
if [[ "$status" != "healthy" ]]; then
  docker logs "$name"
  echo "container never became healthy (last: $status)" >&2
  exit 1
fi

port="$(docker port "$name" 80/tcp | head -1 | awk -F: '{print $NF}')"
"$here/.venv/bin/python" - "http://127.0.0.1:${port}/mcp" <<'EOF'
import asyncio
import sys

from fastmcp import Client


async def main(url: str) -> None:
    async with Client(url) as c:
        tools = sorted(t.name for t in await c.list_tools())
        print("tools:", tools)
        print("echo:", (await c.call_tool("echo", {"message": "hi from docker"})).data)
        print("increment:", (await c.call_tool("increment", {"by": 3})).data)
        info = (await c.call_tool("server_info", {})).data
        print("server_info:", info)
        assert info["pid"] >= 1


asyncio.run(main(sys.argv[1]))
EOF
echo "smoke test passed"
