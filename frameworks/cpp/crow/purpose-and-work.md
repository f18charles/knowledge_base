---
title: Crow Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://crowcpp.org/master/
  - https://github.com/CrowCpp/Crow
  - https://crowcpp.org/master/getting_started/setup/
tags: [frameworks, cpp, crow, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Crow — purpose and work

## What it is / purpose

Crow is a header-only C++ HTTP microframework whose API deliberately mirrors Python's Flask. It exists to make "expose this C++ function over HTTP" a five-line change in an existing CMake project: include a header, declare `CROW_ROUTE`, bind a port, run. It is not a platform — there is no ORM, no validation layer, no auth, no admin UI, no migration tooling. Its scope is the HTTP plumbing around your code: routing with typed path parameters, JSON read/write, middleware, Mustache templates, WebSockets, multipart parsing, and optional TLS/compression/CORS.

Crow suits native services, internal tools, prototypes, embedded-Linux devices, and C++ components that need a small HTTP edge without pulling in a full framework or a second language runtime.

## How it works

**Architecture.** Crow is a set of header files compiled into your binary. Networking sits on standalone Asio (or Boost.Asio when the Boost variant is selected); the HTTP parser, router, and response serializer are Crow's own templates. `crow::SimpleApp` is a thin alias of `crow::App<>` with no middlewares; adding middleware makes the app type `crow::App<MW1, MW2>` — middleware composition is resolved at compile time, so there is no registration cost at runtime and no virtual dispatch per request.

**Request lifecycle.**
1. `app.run()` creates the Asio acceptor, starts the worker thread pool when `.multithreaded()` is set, and posts accept loops.
2. A connection reads bytes into a per-connection buffer; Crow's parser produces a `crow::request` (method, URL, headers, body, params, multipart parts).
3. The router matches the path against the compile-time route trie, converting `<int>`, `<uint>`, `<double>`, `<string>`, `<path>` segments into typed handler arguments.
4. Each middleware's `before_handle(req, res, ctx)` runs in template order, sharing its typed `context` struct with handlers.
5. The matched handler returns a `crow::response` (or a JSON value convertible to one). For streaming, the handler writes chunks and calls `end()`.
6. Middlewares' `after_handle` runs in reverse order; the response is serialized (optionally compressed) and written by Asio. Keep-alive connections loop back to step 2.
7. An unmatched path hits the catch-all route or Crow's default 404.

**Core building blocks.**
- `crow::App<Middlewares...>` / `crow::SimpleApp`, `CROW_ROUTE`, `CROW_BP_ROUTE`.
- `crow::request`, `crow::response`, `crow::json::rvalue` / `crow::json::wvalue`.
- Middleware structs with `struct context`, `before_handle`, `after_handle`.
- `crow::mustache`, `crow::multipart`, `CROW_WEBSOCKET_ROUTE`.
- Asio for the socket layer; OpenSSL only if TLS is enabled.

## Key concepts

| Concept | What it means in practice |
|---|---|
| `CROW_ROUTE(app, pattern)` | Compile-time route registration; handler signature must match `<...>` params. |
| Blueprint | A package of routes under a shared prefix/version registered at startup. |
| `crow::App<MW...>` | App type parameterized by middleware; route handlers can read each MW's context. |
| Middleware context | Typed per-request struct owned by the app and passed by reference to hooks/handlers. |
| `crow::json::rvalue`/`wvalue` | Read-only parsed JSON vs mutable builder JSON; accessors are unchecked. |
| `"POST"_method` | User-defined literal for HTTP verbs accepted by `.methods(...)`. |
| `multithreaded()` | Enables the pool; `.concurrency(n)` caps threads (default hardware concurrency). |
| Header-only | Everything visible in every TU that includes `crow.h`; no separate library to link (except Asio/OpenSSL). |

## Typical stack & ecosystem

- **Build:** CMake with FetchContent or `add_subdirectory`; `Crow::Crow` target; C++17 compiler; standalone Asio or Boost.Asio.
- **Data:** libpqxx / sqlite3 / MongoDB C++ driver / Redis client wrapped in your own repositories; no built-in pool or ORM.
- **Serialization:** `crow::json` in-tree; nlohmann/json or protobuf commonly added for richer needs.
- **Views:** Mustache for HTML; most APIs are JSON-only and skip templates.
- **Realtime:** `CROW_WEBSOCKET_ROUTE` for push channels.
- **Front tier:** nginx/Traefik/Caddy for TLS, HTTP/2, static assets, and rate limiting.
- **Testing:** Catch2/GoogleTest for handler functions; curl/cpp-httplib against `run_async()` instances. No first-party test harness.
- **Observability:** custom middleware for access logs/metrics; nothing built in beyond basic logging macros.

## Deployment / runtime model

One native binary per service, started directly under systemd or in a container. Configure port/bind address, thread count, and TLS files through `app.port().bindaddr().multithreaded().ssl_file()` in code, fed by environment variables or a small config loader. There is no app server, no hot reload, no clustering — scale by running replicas behind a load balancer. Because the app is synchronous inside handlers, throughput is a function of thread count and how much each handler blocks; watch worker saturation and the DB connection count. Graceful shutdown is `app.stop()` (call from a signal handler or coordinating thread) plus joining the run future.

## How it compares to siblings

Against **Drogon**, Crow is smaller and simpler to embed — header-only, no build of the framework, Flask-like handlers — but it has no ORM, DB pools, coroutines, or filters-as-classes, and its handlers block worker threads rather than suspending on async I/O. Against **Pistache**, both are lean routers; Crow is header-only and template-heavy with JSON/Mustache in-tree, while Pistache ships as a compiled library with a REST-description router and an explicit response writer. Against **POCO** and **Qt**, Crow is not a general toolkit or app framework at all — just HTTP.

## Dependencies and machine requirements

- **Toolchain:** C++17 required (Crow 1.3.x; older 1.x lines advertised C++11/14, and pre-1.0 single-header Crow differed); GCC 9+, Clang 10+, MSVC 2019+ recommended. CMake 3.15+; Crow is an INTERFACE library (`Crow::Crow`) — nothing in Crow itself is compiled or linked.
- **Required libraries:** an Asio implementation. Default is standalone Asio via `find_package(asio)` (e.g. `libasio-dev`); configure with `-DCROW_USE_BOOST=ON` to use Boost 1.64+ (Boost.Asio, Boost.System, Boost.DateTime). The HTTP parser, query-string parser, SHA1, and JSON code are vendored in the headers.
- **Optional libraries:** OpenSSL (`-DCROW_ENABLE_SSL=ON` for HTTPS/`wss://`), zlib (`-DCROW_ENABLE_COMPRESSION=ON`), and Python 3 only if you generate the amalgamated `crow_all.h`.
- **System packages (Debian/Ubuntu example):** `build-essential cmake libasio-dev`; add `libssl-dev zlib1g-dev` for SSL/compression, or the Boost dev packages for the Boost variant. Windows: MSVC Build Tools + vcpkg or standalone Asio headers; macOS: Xcode CLT + Homebrew.
- **External services:** none. Crow has no data layer, so a database/cache is needed only if your handlers use one (libpqxx, sqlite3, a Redis client, etc. — your choice).
- **Machine (dev):** 2 cores / 4 GB RAM minimum; 8 GB+ recommended because header-only Crow is recompiled into every translation unit that includes it, and template-heavy builds are slow and memory-hungry. Disk ~1 GB for toolchain + Asio; build trees of a few GB.
- **Machine (prod):** tiny runtime — a few-MB binary plus tens of MB RSS and one stack per pool worker. A small service fits in 1 vCPU / 256–512 MB; size memory by `.concurrency()` × per-thread state and your DB pool.
- **OS / architecture:** Linux, macOS, Windows, BSD — anywhere standalone Asio/Boost.Asio and a C++17 compiler run; x86-64 and ARM.
- **Runtime deps on target:** none beyond the C/C++ runtime and OS networking libraries; OpenSSL/zlib shared libraries only when compiled with SSL/compression.

## Related notes

- `frameworks/cpp/crow/syntax.md` — routes, middleware, JSON, streaming, testing.
- `frameworks/cpp/crow/strengths-and-weaknesses.md` — fit and trade-offs.
- `frameworks/cpp/drogon/purpose-and-work.md` — the batteries-included async alternative.
- `frameworks/cpp/pistache/purpose-and-work.md` — another lean C++ HTTP router.
- `languages/cpp/syntax.md` — C++17 features Crow relies on (lambdas, templates, `std::optional`).
