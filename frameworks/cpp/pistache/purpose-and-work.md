---
title: Pistache Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://pistache.io/
  - https://github.com/pistacheio/pistache
tags: [frameworks, cpp, pistache, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Pistache — purpose and work

## What it is / purpose

Pistache is a small, compiled C++ HTTP and REST framework whose purpose is to make a typed, object-oriented REST API easy to express in C++ without adopting a full application platform. It gives you a router with named path parameters, a request/response model with an explicit `ResponseWriter`, an endpoint with a fixed worker-thread pool, and chunked streaming. It deliberately omits persistence, JSON, validation, authentication, sessions, and templating; those are expected to come from small libraries you already trust. In practice Pistache is chosen for modest internal services, appliances, and native apps that want a clean C++ REST layer and nothing more.

## How it works

**Architecture.** Pistache is a compiled library you link into your binary. Its transport is an internal reactor (epoll on Linux, kqueue on BSD/macOS) rather than Boost.Asio or a thread-per-connection design: an acceptor thread takes connections and a configurable pool of worker threads runs the handlers, each handling a portion of the connections. Above the transport sits `Http::Handler`, an interface with one `onRequest(const Http::Request&, Http::ResponseWriter)` method. `Rest::Router` is itself an `Http::Handler`: it matches the request path against the routes you registered and invokes the bound handler method.

**Request lifecycle.**
1. `server.init(opts)` allocates the reactor, listening sockets, and worker threads according to `threads(n)` and the TCP flags.
2. `server.setHandler(router.handler())` installs the router (or your outermost wrapper handler).
3. `server.start()` begins accepting; the calling thread returns and you keep it alive until shutdown.
4. A worker parses an incoming HTTP/1.1 request into `Http::Request` (method, resource, headers, query, body).
5. `Router::onRequest` matches the method + path pattern, extracting `:param` segments, and calls the bound method with `(request, writer)`.
6. The handler performs its work (validation, repository call) and calls `writer.send(code, body, mime)` or opens `writer.stream(code)` and writes chunks. Returning without consuming the writer is an error in application logic.
7. The response is serialized and sent; keep-alive connections loop back for the next request.
8. `server.shutdown()` stops the acceptor and drains worker activity.

**Core building blocks.**
- `Rest::Router`, `Routes::Get/Post/Put/Delete/Patch`, `Routes::bind`.
- `Http::Request`, `Http::ResponseWriter`, `Http::Code`, `MIME(...)`.
- `Http::Endpoint` and `Http::Endpoint::options()` (threads, flags, max request size).
- `Http::Handler` (custom handlers, wrappers), `Http::listenAndServe<T>` for tiny examples.
- `Pistache::Async::Promise`/`Future` for deferred results; `ResponseStream` for chunked output.

## Key concepts

| Concept | What it means in practice |
|---|---|
| `Rest::Router` | Holds all routes; its `handler()` is installed on the endpoint. |
| `Routes::bind` | Binds a member-function route handler to a live handler object. |
| `:param` segment | Path wildcard extracted with `req.param(":name")`; conversion to int is unchecked. |
| `Http::ResponseWriter` | Move-only response handle; send once or stream chunks. |
| Endpoint threads | Fixed worker pool; handler code blocks a thread, so keep it fast. |
| `Http::Handler` | Single-method interface; the only middleware-like extension point. |
| `MIME(A, B)` | Content-type macro, e.g. `MIME(Application, Json)` (the JSON itself is yours). |
| Missing layers | No ORM, JSON, validation, auth, or config framework — all application code. |

## Typical stack & ecosystem

- **Build:** CMake (or Meson), `find_package(Pistache)`; C++17 compiler; nlohmann/json added separately.
- **Data:** sqlite3 or libpqxx behind a repository class, one connection per worker thread or a small pool.
- **HTTP client / front:** nginx, Traefik, or Caddy up front for TLS, HTTP/2, compression, and static files.
- **Testing:** Catch2/GoogleTest for units; curl or a C++ HTTP client against a test-port endpoint for integration.
- **Operations:** your own logging and metrics around handlers; no built-in observability. systemd/docker restart policies handle lifecycle.
- **Community:** much smaller than Drogon or Crow — expect to rely on the repository headers and examples.

## Deployment / runtime model

Compile and link the library into one binary; run the binary directly (systemd/container). Bind to localhost or a private interface behind a reverse proxy that terminates TLS. The tuning knob is the endpoint worker-thread count: each connection handling occupies one worker while it runs, so throughput depends on how long handlers hold the thread. Configuration is plain C++ constructed at startup (environment variables parsed by your code), and there is no hot reload or admin endpoint. Shutdown is explicit: install signal handling that calls `server.shutdown()` so orchestrators can drain cleanly; give the process a termination grace period at least as long as your slowest handler.

## How it compares to siblings

Against **Crow**, Pistache is also a lean router but differs in style: a compiled library rather than header-only, class-method handlers and `ResponseWriter` instead of Flask-like lambdas returning responses, and no JSON/Mustache/WebSocket batteries in the core. Against **Drogon**, Pistache is far smaller — no ORM, DB pools, coroutines, or filters-as-classes; its handlers block worker threads the same way Crow's do. Against **POCO**, Pistache does HTTP routing only, while POCO supplies the whole application stack (networking, data, crypto, configuration, logging). Against **Boost.Asio/Beast**, Pistache is a ready REST layer rather than raw sockets and HTTP primitives.

## Dependencies and machine requirements

- **Toolchain:** C++17 required (current Pistache master/0.0.5+; older 0.0.x releases were C++14). GCC 9+, Clang 10+, MSVC 2019+; recent releases list Linux, macOS, Windows, and BSD as targets (with per-platform build notes in the repo). Build with Meson ≥ 0.55 + Ninja (documented path; CMake support for building Pistache also exists), or consume a distro package via pkg-config (`libpistache`) / `pkg_check_modules`.
- **Required libraries (current master):** libevent, RapidJSON, Howard Hinnant's date library, and OpenSSL when built with `-DPISTACHE_USE_SSL=true`. Optional content encodings: Brotli, zstd, deflate (`PISTACHE_USE_CONTENT_ENCODING_*`, off by default); GoogleTest and Doxygen only for tests/docs. **Caveat:** earlier 0.0.x releases used Pistache's own epoll/kqueue reactor and had a much smaller dependency set — verify against the version you pin.
- **System packages (Debian/Ubuntu example):** `build-essential meson ninja-build pkg-config libevent-dev libssl-dev librapidjson-dev` plus `libbrotli-dev libzstd-dev zlib1g-dev` if you enable encodings; the distro package `libpistache-dev` (Debian 12+, Ubuntu 23.10+) avoids building from source. macOS: Homebrew (`meson ninja libevent openssl rapidjson`); Windows: MSVC Build Tools + vcpkg/Meson (see `Building on Windows.txt`).
- **External services:** none. No DB, JSON, or auth layer is bundled — add nlohmann/json, sqlite3/libpqxx, etc. in your own handlers/repositories if needed.
- **Machine (dev):** 2 cores / 4 GB RAM minimum; 8 GB recommended for debug builds and linking. Disk ~1 GB for toolchain + deps, a few GB for the build tree — noticeably lighter to build than Qt or Boost.
- **Machine (prod):** very small — a single binary of a few MB, tens of MB RSS plus one stack per endpoint worker thread. 1 vCPU / 256–512 MB is enough for low-traffic services; plan 1–2 vCPU / 1–2 GB for moderate traffic and size `.threads(n)` to the DB pool.
- **OS / architecture:** Linux (primary; epoll), macOS, BSD, and Windows in current releases (verify the pinned version); x86-64, arm64, and other Debian architectures. TLS is usually terminated by a reverse proxy.
- **Runtime deps on target:** the compiled binary plus shared libraries (libevent, OpenSSL, brotli/zstd if enabled); no interpreter runtime.

## Related notes

- `frameworks/cpp/pistache/syntax.md` — routing, endpoint wiring, wrapper middleware, persistence, testing.
- `frameworks/cpp/pistache/strengths-and-weaknesses.md` — when this trade-off makes sense.
- `frameworks/cpp/crow/purpose-and-work.md` — header-only, template-heavy sibling.
- `frameworks/cpp/drogon/purpose-and-work.md` — full async framework alternative.
- `languages/cpp/syntax.md` — C++ used in handlers and repositories.
