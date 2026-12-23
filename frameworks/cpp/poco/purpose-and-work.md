---
title: POCO Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://pocoproject.org/
  - https://docs.pocoproject.org/
  - https://github.com/pocoproject/poco
tags: [frameworks, cpp, poco, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# POCO — purpose and work

## What it is / purpose

POCO (POrtable COmponents) is a general-purpose C++ class library and application framework, closer in spirit to Java's standard library or .NET's BCL than to a web microframework. It fills the gaps the C++ standard library leaves open: sockets and HTTP/HTTPS/FTP/SMTP clients and servers, TLS, SQL access with pooled sessions, JSON/XML, cryptography, JWT, Redis/MongoDB clients, zip archives, logging, configuration, CLI parsing, timers, threads, and a `ServerApplication` lifecycle. For web work, POCO's purpose is to let a C++ process be a complete network service — HTTPS server, database access, config, logging, graceful termination — using one coherent, well-documented toolkit with stable conventions.

POCO is chosen when a team wants a mature, broadly scoped C++ toolkit rather than a web-first framework, or when an application already uses POCO for non-web modules (SFTP, mail, crypto, zip, config) and needs to expose HTTP from the same process.

## How it works

**Architecture.** POCO is split into libraries: `Foundation` (threads, events, logging, timers, notifications, configuration, `SharedPtr`/`AutoPtr`), `Net` (sockets, `TCPServer`, `HTTPServer`, `HTTPClientSession`, WebSockets, TLS via OpenSSL), `Util` (application framework: `Application`, `ServerApplication`, `LayeredConfiguration`, `OptionSet`, `HelpFormatter`), `Data` (SQL `Session`, `Statement`, `RecordSet`, `SessionPool`, connectors), plus `JSON`, `XML`, `Crypto`, `JWT`, `Redis`, `MongoDB`, `Zip`, `Prometheus`, and more. `Poco::Net::HTTPServer` is built on `TCPServer`, which uses a `Poco::ThreadPool`: each accepted connection is served by a thread from the pool, one HTTP request at a time per connection (keep-alive reuses the thread for the next request on that connection).

**Request lifecycle.**
1. `POCO_SERVER_MAIN(ApiServer)` generates `main`, constructs the application, loads layered configuration, and calls `initialize()` then `main()`.
2. `initialize()` typically calls `loadConfiguration()`; `defineOptions()` registers CLI flags such as `--port`, bound to config keys.
3. `main()` creates `ServerSocket`, sets `HTTPServerParams` (`maxThreads`, `maxQueued`, keep-alive, timeouts), constructs `HTTPServer` with an `HTTPRequestHandlerFactory`, and calls `start()`.
4. The acceptor hands each connection to the thread pool. The connection reads an HTTP request into `HTTPServerRequest`.
5. The thread calls `factory.createRequestHandler(req)`. Your factory inspects `req.getURI()` and returns a new `HTTPRequestHandler` (or `nullptr` for 404).
6. `handler.handleRequest(req, res)` runs. It sets status/content type and writes the body via `res.send()` (or `res.sendFile`, streaming, chunked encoding), usually querying `Poco::Data::SessionPool`.
7. POCO serializes the response, keeps the connection alive if requested, and deletes the handler.
8. `waitForTerminationRequest()` unblocks on SIGINT/SIGTERM; `server.stop()` drains the pool and the process exits.

**Core building blocks.**
- `Poco::Util::ServerApplication` / `Application`, `LayeredConfiguration`, `OptionSet`.
- `Poco::Net::HTTPServer`, `HTTPServerParams`, `ServerSocket`/`SecureServerSocket`, `HTTPRequestHandler`, `HTTPRequestHandlerFactory`.
- `Poco::Net::HTTPClientSession`/`HTTPSClientSession` for upstream calls; `Poco::Net::WebSocket` for realtime.
- `Poco::Data::SessionPool`, `Session`, `Statement`, `RecordSet`; `Poco::JSON::Object`/`Parser`.
- `Poco::Logger`/`LogStream`, `Poco::Timer`, `Poco::ThreadPool`, `Poco::NotificationQueue`, `Poco::Activity`.

## Key concepts

| Concept | What it means in practice |
|---|---|
| `ServerApplication` | Process lifecycle: config loading, CLI options, logging, termination wait. |
| `HTTPRequestHandlerFactory` | Per-request dispatch on URI; returns a fresh handler or `nullptr` (404). |
| `HTTPRequestHandler` | One method, `handleRequest(req, res)`; handler is owned and deleted by POCO. |
| `HTTPServerParams` | Thread-pool sizing (`maxThreads`, `maxQueued`), keep-alive, timeouts. |
| `LayeredConfiguration` | Priority-ordered config: defaults, files, environment, command line. |
| `SessionPool` | Thread-safe pool of DB `Session`s; one session per unit of work. |
| `Poco::JSON::Object` + `Parser` | Build and parse JSON with `Dynamic::Var` values. |
| `Poco::Timer` / `ThreadPool` | Background work; handlers must not block the server pool for long. |
| Handler decoration | The middleware substitute: return a handler that wraps another handler. |

## Typical stack & ecosystem

- **HTTP/S:** `HTTPServer` + `SecureServerSocket`/`Context` for TLS, or plain HTTP behind nginx. HTTP/2 is done at the proxy.
- **Data:** `Poco::Data::SessionPool` with `DataPostgreSQL`, `DataMySQL`, or `DataSQLite`; `RecordSet` for queries, raw SQL for writes. Migrations via external tools.
- **Serialization:** `Poco::JSON`; XML via `Poco::XML`/`Poco::XML::DOM`; protobuf/gRPC would be added separately.
- **Security:** `Poco::Crypto` (OpenSSL), `Poco::JWT` for token minting/verification, `Poco::Net::HTTPBasicCredentials`/digest helpers for basic auth.
- **Ops:** `Poco::Logger` channels (console/file/syslog/event log), `Poco::Prometheus` for metrics (1.13), `Poco::Util::ServerApplication` for config and shutdown.
- **Build/deps:** CMake with `find_package(Poco COMPONENTS ...)`, vcpkg/Conan ports; optional deps per component (OpenSSL, libpq, MySQL client, SQLite, zlib, PCRE).
- **Testing:** CppUnit (`Poco::CppUnit`) for unit tests, `HTTPClientSession` against an in-process server for integration.

## Deployment / runtime model

POCO apps are native binaries, typically started by systemd or a container entrypoint. Configuration comes from a properties/XML/JSON file plus environment variables and CLI flags, resolved through `LayeredConfiguration`; `--help` and option validation come from `OptionSet`/`HelpFormatter`. Runtime tuning is server-pool sizing (`maxThreads`, `maxQueued`) and DB pool sizing (`SessionPool` min/max/idle); thread-per-connection means memory grows with concurrent connections, so front it with a reverse proxy and keep handlers fast. TLS can terminate in-process via `SecureServerSocket` or at the proxy. Graceful shutdown is `waitForTerminationRequest()` + `server.stop()`; orchestrators should allow enough grace time for active handlers. POCO has no hot reload — restart to apply configuration.

## How it compares to siblings

Against **Drogon**, POCO is broader but lower-level on the web side: no router, filters, or coroutines, and thread-per-connection instead of event loops, but it brings a full toolkit (mail, FTP, crypto, JWT, zip, config, logging) and a long history. Against **Crow** and **Pistache**, POCO is not a microframework at all — HTTP dispatch is manual URI checks and handler decoration — but its `ServerApplication`, `Data`, and `Util` layers replace what those frameworks leave to you. Against **Boost.Asio**, POCO is higher-level and more opinionated with ready HTTP/Data/Config components, while Asio is a low-level async I/O foundation you build on.

## Dependencies and machine requirements

- **Toolchain (POCO 1.13, the version these notes target):** C++14 baseline (C++17/20 supported); GCC 7+, Clang 5+ (libstdc++ or libc++), MSVC 2017+ (v141); CMake 3.10+. **Version caveat:** current POCO main (1.15.x, 2026) moved to **C++20 and CMake 3.26+**, so pin 1.13 if you rely on the 1.13 idioms above.
- **Required libraries (modular):** `PocoFoundation`, `PocoNet`, `PocoUtil` for the `ServerApplication` + `HTTPServer` sketch. Add only the modules you use: `PocoData` + connector (`PocoDataPostgreSQL`, `PocoDataMySQL`, `PocoDataSQLite`, `PocoDataODBC`), `PocoJSON`, `PocoCrypto`, `PocoJWT`, `PocoRedis`, `PocoMongoDB`, `PocoZip`, `PocoPrometheus`.
- **Optional/native dependencies:** OpenSSL 1.1.1+ (TLS, crypto, JWT; Windows can use SChannel for TLS instead), zlib (zip/compression), PCRE2 (regular expressions), libpq (PostgreSQL), MySQL/MariaDB client, libsqlite3, ODBC manager, Apache/APR (some XML/zip extras).
- **System packages (Debian/Ubuntu example):** `build-essential cmake libssl-dev zlib1g-dev libpcre2-dev`; add `libpq-dev libmysqlclient-dev libsqlite3-dev unixodbc-dev` for Data connectors. macOS: Xcode CLT + Homebrew (`cmake openssl mysql-client libpq`); Windows: MSVC Build Tools + OpenSSL via WinGet/vcpkg, or vcpkg/Conan packages.
- **External services:** none required. A database only if `Poco::Data` connectors are enabled, TLS certificates only for HTTPS listeners, signing keys only for `Poco::JWT`.
- **Machine (dev):** 2 cores / 4 GB RAM minimum; 8–16 GB recommended when building many modules and connectors (each is its own library and linking gets heavy). Disk ~1–2 GB for toolchain + deps, several GB for the build tree and vcpkg/Conan caches.
- **Machine (prod):** small native footprint. `HTTPServer` takes one thread per active connection from its pool, so memory ≈ `maxThreads` × thread stack (only touched pages count) + app state. 1–2 vCPU / 512 MB–1 GB handles modest services; 2–4 vCPU / 2–4 GB for busier ones. Link only the modules you need to keep binary/disk size down.
- **OS / architecture:** Linux, macOS, Windows, and embedded Linux (cross-compilation via a CMake toolchain file); x86-64, ARM, and other POSIX targets.
- **Runtime deps on target:** the linked POCO libraries plus OpenSSL and DB client libraries if enabled; no interpreter runtime.

## Related notes

- `frameworks/cpp/poco/syntax.md` — `ServerApplication`, handlers, Data, JSON, timers, testing.
- `frameworks/cpp/poco/strengths-and-weaknesses.md` — trade-offs and fit.
- `frameworks/cpp/drogon/purpose-and-work.md` — web-first async alternative.
- `frameworks/cpp/qt/purpose-and-work.md` — another broad C++ application framework, GUI-centric.
- `languages/cpp/syntax.md` — C++14/17 constructs used across POCO APIs.
