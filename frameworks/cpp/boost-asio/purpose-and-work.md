---
title: Boost.Asio Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://www.boost.org/doc/libs/latest/doc/html/boost_asio.html
  - https://think-async.com/Asio/
  - https://github.com/chriskohlhoff/asio
tags: [frameworks, cpp, boost-asio, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Boost.Asio — purpose and work

## What it is / purpose

Boost.Asio is a **low-level asynchronous I/O library, not a web framework and not an MVC stack**. Its purpose is to give C++ a portable, completion-based model for network and timer operations: one API over IOCP, epoll, kqueue, and select, with operation completion delivered to handlers that run on an execution context. It provides execution contexts, timers, sockets, buffers, strands, cancellation, and C++20 coroutine integration — and deliberately stops there. Everything a web framework would add (HTTP, routing, request/response objects, middleware, validation, persistence, configuration, authentication) is either built by you or supplied by sibling libraries such as Boost.Beast (HTTP/WebSocket), Boost.JSON, and Boost.MySQL.

Choose Asio when you are building the protocol or service layer yourself: a custom binary protocol, a high-performance proxy, a WebSocket gateway on top of Beast, a device-facing server, or a long-lived client with strict concurrency requirements. If you need a ready HTTP API framework, Asio is the wrong altitude — Drogon, Crow, POCO, or a non-C++ stack is the better tool.

## How it works

**Architecture.** The unit of execution is an `io_context` (or `thread_pool`, or an executor from any Asio-aware library). You initiate asynchronous operations on I/O objects (`steady_timer`, `ip::tcp::acceptor`, `ip::tcp::socket`, `ssl::stream`, etc.), passing a completion token. Asio registers the operation with the OS poller (epoll/kqueue/IOCP); when it completes, the handler is queued on the object's executor. One or more threads call `io.run()`, which dequeues and invokes handlers. There is no thread-per-connection: thousands of sessions share a handful of threads. The handler model has evolved into an executor/associated-executor design, so an operation can be directed to run on a specific strand or thread pool.

**Operation lifecycle (HTTP-like service on raw Asio).**
1. `io_context io;` is created; an acceptor is opened on an endpoint.
2. `co_spawn(io, listen(acceptor), detached)` or `acceptor.async_accept(...)` waits for connections.
3. Each accepted socket is handed to a session coroutine or callback chain; `async_read_until(socket, buf, "\r\n\r\n")` reads a request head, you parse the request line and headers yourself.
4. The application routes `method + target` to a handler; the handler either computes a response or awaits DB/upstream work (ideally through async clients or a `thread_pool` offload).
5. `async_write` sends the response; keep-alive loops back to step 3 on the same session, otherwise the socket closes.
6. The session coroutine ends (or an error handler runs); `co_spawn`'s completion handler observes exceptions.
7. On shutdown, a `signal_set` triggers `acceptor.close()` and cancellation; `io.stop()` ends `run()`.

**Core building blocks.**
- Execution: `io_context`, `thread_pool`, `any_io_executor`, `strand`, `executor_work_guard`, `post`/`dispatch`/`defer`.
- Operations: `steady_timer`, `ip::tcp::{acceptor, socket, resolver}`, `async_read`/`async_write`/`async_read_until`, `streambuf`, `ssl::stream`.
- Composition tokens: callbacks, `use_future`, `use_awaitable`, `deferred`, `as_tuple`, `redirect_error`; `co_spawn`, `awaitable<T>`, `this_coro::executor`; `awaitable_operators` and `experimental::channel`.
- Cancellation and lifecycle: per-operation `cancellation_signal`/`cancellation_slot`, `signal_set`, socket `cancel()`/`close()`.

## Key concepts

| Concept | What it means in practice |
|---|---|
| `io_context` | Queue of ready handlers + OS polling; `run()` on one or more threads. |
| Completion token | How an operation returns its result: callback, future, `use_awaitable`, deferred. |
| Handler / coroutine | The code that runs when an operation completes; must not block. |
| `strand` | Serializes handlers sharing it, so session state needs no mutex. |
| Buffer lifetime | `asio::buffer` is non-owning; storage must outlive the operation. |
| `error_code` | Callback-style error report; `use_awaitable` throws `system_error` instead. |
| `thread_pool` | Separate pool for blocking work (DB drivers, filesystem, crypto). |
| Nothing web-specific | No HTTP parser, router, middleware, DB, validation, or config. |

## Typical stack & ecosystem

- **HTTP/WebSocket:** Boost.Beast on top of Asio (`beast::http`, `websocket::stream`); or write a minimal parser for internal protocols.
- **Serialization:** Boost.JSON, nlohmann/json, protobuf — all independent of Asio.
- **TLS:** `asio::ssl::stream` over OpenSSL; certificate/context setup is manual.
- **DB:** Asio has no database layer; use async drivers (Boost.MySQL, Redis async clients, libpq async APIs, or a `thread_pool` wrapper around blocking drivers).
- **Timers and scheduling:** `steady_timer` chains for retries, heartbeats, and deadlines.
- **Testing:** Boost.Test / GoogleTest / Catch2; loopback sockets, `local::connect_pair`, or `io.run_for()` for deterministic time control.
- **Ops:** your own logging, metrics, health endpoints, config loader; signals via `signal_set`.

## Deployment / runtime model

Asio code compiles into a single native binary (header-mostly with a small compiled part, or Boost's prebuilt libs). Runtime is one process with an `io_context` and a chosen number of `run()` threads (often `hardware_concurrency`, occasionally one loop per core plus a separate blocking pool). There is no app server, no request isolation, and no built-in backpressure: you decide how many connections to accept, how big buffers are, and what deadlines apply. Configuration is plain C++ values loaded at startup. Graceful shutdown is application code: close acceptors to stop new connections, signal sessions to finish, let `io.run()` drain, join threads. Because failures are often partial (one connection's error, not a process crash), observability must be built per component — log handler exceptions and track connection counts yourself.

## How it compares to siblings

Asio sits one level below every web framework in this repo: Drogon and Crow hide it (Crow directly, Drogon via its own Trantor loop), POCO builds its blocking `HTTPServer` on sockets and threads instead of an async loop, and Qt has its own event loop with `QTcpServer`/`QNetworkAccessManager`. Asio's closest peer is Boost.Beast, which supplies HTTP/WebSocket on top of Asio; without Beast, Asio is less a framework than a foundation for writing servers, proxies, and clients with full control over memory, concurrency, and cancellation. Compared with Node's event loop, Asio offers the same non-blocking model with compile-time typing, explicit buffer lifetimes, and no GC pauses — at the cost of significantly more code.

## Dependencies and machine requirements

- **Toolchain:** C++14 minimum for Boost 1.8x (GCC 7+, Clang 5+, MSVC 2017+); **C++20 compiler required for `awaitable`/`co_spawn`/channels** (GCC 11+, Clang 14+, MSVC 2022 recommended). CMake 3.15+ or Boost.Build (`b2`). Asio-only projects need **no compiled Boost libraries** (Boost.System has been header-only since 1.69).
- **Required libraries:** Boost 1.78+ headers (Asio + System; `boost/asio.hpp`) **or** standalone Asio 1.28+ (header-only, no Boost install; required for `any_io_executor`, `deferred`, `experimental::channel` in these notes).
- **Optional libraries:** OpenSSL 1.1.1+ (only for `asio::ssl::stream` TLS); Boost.Beast (same Boost release) for HTTP/WebSocket; Boost.MySQL, libpqxx, sqlite3, etc. for data — all independent packages.
- **System packages (Debian/Ubuntu example):** `build-essential cmake libboost-dev` (or `libasio-dev` for standalone); add `libssl-dev` for TLS and `libboost-all-dev` if using Beast plus other compiled Boost libraries. Windows: MSVC Build Tools + Boost headers/vcpkg; macOS: Xcode CLT + Homebrew Boost.
- **External services:** none. Asio is I/O primitives only — database/cache services are needed only if your app uses them (and blocking DB clients belong behind a `thread_pool`).
- **Machine (dev):** 2 cores / 4 GB RAM minimum; 8 GB recommended for heavy Boost/Beast template compiles — build time and RAM are the main cost. Disk ~1 GB for toolchain + Boost headers, several GB for build trees.
- **Machine (prod):** extremely small: a few threads, per-connection buffers, and coroutine frames dominate memory. 1 vCPU / 256–512 MB can hold thousands of idle sockets; size RAM as expected concurrent connections × buffer size (e.g. 10k connections × 8–16 KB ≈ 80–160 MB) plus coroutine state. No GC or runtime.
- **OS / architecture:** Windows (IOCP), Linux (epoll), macOS/BSD (kqueue), plus other POSIX targets; x86-64, ARM, RISC-V, and embedded Linux toolchains.
- **Runtime deps on target:** libc/libstdc++ only, plus OpenSSL if TLS is compiled in; header-only means no Asio shared library to deploy.

## Related notes

- `frameworks/cpp/boost-asio/syntax.md` — execution contexts, sockets, coroutines, strands, errors, testing.
- `frameworks/cpp/boost-asio/strengths-and-weaknesses.md` — when the low-level route is justified.
- `frameworks/cpp/drogon/purpose-and-work.md` — a ready web framework built on the same event-loop idea.
- `frameworks/cpp/crow/purpose-and-work.md` — HTTP microframework on Asio.
- `languages/cpp/syntax.md` — C++20 coroutines and lambdas used by Asio handlers.
