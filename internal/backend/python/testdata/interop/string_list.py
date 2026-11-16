"""Python peer for cross-language string-list request and response checks."""

from __future__ import annotations

import sys

import generated as api
from common import StreamConnection, TcpTransport, listen_once, main as run_peer, run_client_flow


EXPECTED_TAGS = ["alpha", "beta"]


async def serve_connection(connection: StreamConnection) -> None:
    query = await api.ServerReady(TcpTransport(connection)).recv_query()
    if isinstance(query, api.Closed):
        raise RuntimeError("received Close while expecting Query")
    if query.message.id != "query-list" or query.message.tags != EXPECTED_TAGS:
        raise RuntimeError("server received an unexpected Query list")
    result = api.Result.model_validate({"id": query.message.id, "tags": EXPECTED_TAGS})
    ready = await query.session.send_result(result)
    await ready.recv_close()


async def run_server(port: int) -> None:
    await listen_once(port, serve_connection)


async def run_client_session(connection: StreamConnection) -> None:
    session = api.ClientReady(TcpTransport(connection))
    query = api.Query.model_validate({"id": "query-list", "tags": EXPECTED_TAGS})
    waiting = await session.send_query(query)
    result = await waiting.recv_result()
    if isinstance(result, api.Closed):
        raise RuntimeError("received Close while expecting Result")
    if result.message.id != "query-list" or result.message.tags != EXPECTED_TAGS:
        raise RuntimeError("client received an unexpected Result list")
    await result.session.close()


async def run_client(port: int) -> None:
    await run_client_flow(port, run_client_session)


if __name__ == "__main__":
    raise SystemExit(run_peer(sys.argv[1:], run_server, run_client))
