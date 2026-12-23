---
title: Pistache Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://pistache.io/
  - https://github.com/pistacheio/pistache
tags: [frameworks, cpp, pistache, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Pistache — syntax

Pistache is a compiled C++ HTTP/1.1 and REST framework built around a `Rest::Router` of handler methods, an `Http::Endpoint` with a worker-thread pool, and a one-shot `Http::ResponseWriter`. Its style is classic object-oriented: handler methods take `(const Rest::Request&, Http::ResponseWriter)`, are bound to routes with `Routes::Get/Post/...` and `Routes::bind`, and `router.handler()` is installed on the endpoint. It ships no database, JSON, or validation library — examples pair it with nlohmann/json and a C/C++ DB driver.

## Brief history / versions

- **2013–2016** — Pistache starts as a modern C++ REST toolkit; the low-level `Http::Handler::onRequest` interface and `Http::listenAndServe` are the first API.
- **0.0.x line** — `Rest::Router` + `Routes::bind` routing and `Http::ResponseWriter` become the documented way to build APIs; CMake/Meson builds, epoll/kqueue reactor.
- **0.0.4–0.0.5** — Modernized CMake packaging, broader compiler support, continued fixes; namespace `Pistache::`.
- **Today** — Intentionally small: routing, HTTP parsing, streaming, `Pistache::Async` promises. TLS is normally terminated by a reverse proxy; Windows is not a first-class target. Pin a version — APIs moved between 0.0.x releases.

## Feature overview

**Routing and handlers**
- `Routes::Get/Post/Put/Delete/Patch(router, pattern, Routes::bind(&Class::method, &instance))`
- Path parameters `:id` via `req.param(":id").as<int>()`; query via `req.query().get("page")`; wildcards
- Low-level `Http::Handler::onRequest(req, writer)` as an escape hatch and wrapper point
- No route groups/blueprints; compose routers/handlers by hand

**HTTP surface**
- `Http::Endpoint` options: `.threads(n)`, `.flags(Tcp::Options::ReuseAddr)`, `.maxRequestSize(...)`
- `Http::ResponseWriter::send(code, body, MIME(...))`, `writer.stream(code)` for chunked bodies
- `Http::Request::body()`, `headers().getRaw("...")`, `query()`, `param()`
- `Pistache::Async::Promise`/`Future` for deferred completion; no coroutine API

**Data, validation, errors**
- No JSON, ORM, DB pool, validation, or auth — bring nlohmann/json, libpqxx/sqlite3, your own auth check
- Errors are status codes + bodies you choose (`Http::Code::Ok/Created/Bad_Request/Not_Found/Unprocessable_Entity/Internal_Server_Error`)
- No middleware chain; wrap `Http::Handler` for cross-cutting concerns (auth, logging) or check inside handlers

## Outline

- Build and bootstrap
- Routing and handler classes
- Configuration and endpoint wiring
- Middleware pattern (handler wrapper)
- Persistence and data access
- Validation and error responses
- Async, concurrency, streaming
- Testing
- Unique-syntax / API cheat sheet
- Deliberately missing
- Pitfalls worth internalizing

## Build and bootstrap

```cmake
# CMakeLists.txt
find_package(Pistache REQUIRED)          # or add_subdirectory(pistache)
target_link_libraries(api PRIVATE pistache)
# nlohmann/json is not a Pistache dependency — add it yourself if you want JSON
```

```cpp
#include <pistache/endpoint.h>
#include <pistache/http.h>
#include <pistache/router.h>

using namespace Pistache;

int main() {
    Rest::Router router;
    ProductApi api;                                     // defined below
    Routes::Get(router, "/api/v1/products",     Routes::bind(&ProductApi::list, &api));
    Routes::Get(router, "/api/v1/products/:id", Routes::bind(&ProductApi::get,  &api));
    Routes::Post(router, "/api/v1/products",    Routes::bind(&ProductApi::create, &api));

    Http::Endpoint server(Address("0.0.0.0", Port(8080)));
    auto opts = Http::Endpoint::options()
                    .threads(4)                         // worker threads serving connections
                    .flags(Tcp::Options::ReuseAddr)
                    .maxRequestSize(1024 * 1024);       // 1 MiB request cap
    server.init(opts);
    server.setHandler(router.handler());                // router exposes an Http::Handler
    server.start();                                     // begins accepting connections
    wait_for_sigterm();                                 // your signal/event wait (app code)
    server.shutdown();                                  // stop accepting and drain workers
}
```

## Routing and handler classes

```cpp
#include <pistache/router.h>
#include <nlohmann/json.hpp>

class ProductApi {
public:
    // Handler signature: (const Rest::Request&, Http::ResponseWriter)
    void list(const Rest::Request& req, Http::ResponseWriter res) {
        auto page = req.query().get("page").value_or("1");   // Optional<std::string>
        nlohmann::json out = {{"page", std::stoi(page)}, {"items", nlohmann::json::array()}};
        res.send(Http::Code::Ok, out.dump(), MIME(Application, Json));
    }

    void get(const Rest::Request& req, Http::ResponseWriter res) {
        int id = req.param(":id").as<int>();                 // ":id" from the route pattern
        if (id <= 0) {
            res.send(Http::Code::Bad_Request,
                     R"({"error":"invalid id"})", MIME(Application, Json));
            return;
        }
        nlohmann::json out = {{"id", id}, {"name", "Widget"}};
        res.send(Http::Code::Ok, out.dump(), MIME(Application, Json));
    }

    void create(const Rest::Request& req, Http::ResponseWriter res) {
        auto body = nlohmann::json::parse(req.body(), nullptr, false);  // no-throw parse
        if (body.is_discarded() || !body.contains("name")) {
            res.send(Http::Code::Unprocessable_Entity,
                     R"({"error":"name is required"})", MIME(Application, Json));
            return;
        }
        res.send(Http::Code::Created, R"({"id":1})", MIME(Application, Json));
    }
};
```

## Configuration and endpoint wiring

```cpp
// No DI/configuration container: build dependencies in main and pass them to
// handler objects before binding routes.
struct Config { std::string db_path = "/var/lib/shop/shop.db"; int threads = 4; int port = 8080; };
Config cfg = load_config_from_env();            // your code

auto opts = Http::Endpoint::options()
                .threads(cfg.threads)
                .flags(Tcp::Options::ReuseAddr)
                .maxRequestSize(2 * 1024 * 1024);
Http::Endpoint server(Address("0.0.0.0", Port(cfg.port)));
server.init(opts);
server.setHandler(router.handler());
```

## Middleware pattern (handler wrapper)

```cpp
// No middleware chain exists: wrap the router's Http::Handler in a decorator and
// install the outermost one on the endpoint.
class AuthGate : public Http::Handler {
public:
    HTTP_PROTOTYPES(AuthGate)                       // Pistache macro generating handler glue
    explicit AuthGate(Http::Handler::SharedPtr next) : next_(std::move(next)) {}

    void onRequest(const Http::Request& req, Http::ResponseWriter writer) override {
        auto auth = req.headers().getRaw("Authorization").value_or("");
        if (auth.rfind("Bearer ", 0) != 0) {
            writer.send(Http::Code::Unauthorized,
                        R"({"error":"unauthenticated"})", MIME(Application, Json));
            return;                                 // writer consumed; do not delegate
        }
        next_->onRequest(req, std::move(writer));   // hand off to the router
    }
private:
    Http::Handler::SharedPtr next_;
};
// server.setHandler(std::make_shared<AuthGate>(router.handler()));
// For public routes, bind a separate endpoint handler or exempt by path in the wrapper.
```

## Persistence and data access

```cpp
// Pistache ships no data layer. One connection per endpoint thread (or a small pool)
// avoids lock contention; repositories are called from handlers and must be thread-safe.
#include <sqlite3.h>
#include <optional>

class ProductRepo {
public:
    explicit ProductRepo(const std::string& path) {
        if (sqlite3_open(path.c_str(), &db_) != SQLITE_OK)
            throw std::runtime_error("cannot open database");
        sqlite3_busy_timeout(db_, 2000);
    }
    ~ProductRepo() { sqlite3_close(db_); }

    std::optional<std::pair<int, std::string>> find(int id) {
        sqlite3_stmt* stmt = nullptr;
        if (sqlite3_prepare_v2(db_, "SELECT id, name FROM products WHERE id = ?", -1, &stmt, nullptr) != SQLITE_OK)
            return std::nullopt;
        sqlite3_bind_int(stmt, 1, id);
        std::optional<std::pair<int, std::string>> out;
        if (sqlite3_step(stmt) == SQLITE_ROW) {
            out = {sqlite3_column_int(stmt, 0),
                   reinterpret_cast<const char*>(sqlite3_column_text(stmt, 1))};
        }
        sqlite3_finalize(stmt);                     // finalize on every path
        return out;
    }
private:
    sqlite3* db_ = nullptr;
};
```

## Validation and error responses

```cpp
// Validation is ordinary C++: check, then send a 4xx with your error JSON.
void ProductApi::create(const Rest::Request& req, Http::ResponseWriter res) {
    auto body = nlohmann::json::parse(req.body(), nullptr, false);
    if (body.is_discarded()) {
        res.send(Http::Code::Bad_Request, R"({"code":"INVALID_JSON"})", MIME(Application, Json));
        return;
    }
    if (!body.contains("name") || !body["name"].is_string() || body["name"].get<std::string>().empty()) {
        res.send(Http::Code::Unprocessable_Entity,
                 R"({"code":"VALIDATION_FAILED","field":"name"})", MIME(Application, Json));
        return;
    }
    try {
        // repository insert ...
        res.send(Http::Code::Created, R"({"id":1})", MIME(Application, Json));
    } catch (const std::exception&) {
        res.send(Http::Code::Internal_Server_Error,
                 R"({"code":"INTERNAL"})", MIME(Application, Json));
    }
}
```

## Async, concurrency, streaming

```cpp
// Concurrency = endpoint worker threads. Handlers block their thread; keep them short
// or move work to your own bounded pool. For chunked bodies:
void ProductApi::exportCsv(const Rest::Request&, Http::ResponseWriter res) {
    auto stream = res.stream(Http::Code::Ok);
    stream << "id,name\n" << flush;
    for (int id = 1; id <= 3; ++id) stream << id << ",item" << id << '\n';
    // stream ends when the ResponseStream leaves scope
}

// Deferred completion uses Pistache::Async::Promise / Future instead of C++ coroutines.
// Never block all endpoint threads on a shared slow dependency.
```

## Testing

```cpp
// No test harness or in-process client ships with Pistache. Unit-test repositories
// and validation as plain C++ (Catch2/GoogleTest), and integration-test over HTTP.
TEST(ProductRepo, FindsInsertedRow) { /* open temp sqlite db, insert, find */ }

// Integration sketch: start the endpoint on a test port, call it with curl/cpr, stop it.
int main() {
    Rest::Router router;
    Routes::Get(router, "/ping", Routes::bind(&Health::ping, &health));
    Http::Endpoint server(Address("127.0.0.1", Port(18080)));
    server.init(Http::Endpoint::options().threads(1));
    server.setHandler(router.handler());
    server.start();
    // ... external test process calls GET http://127.0.0.1:18080/ping ...
    server.shutdown();
}
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Router | `Rest::Router router;` | bind routes before `setHandler` |
| Route | `Routes::Get(router, "/p/:id", Routes::bind(&Api::get, &api));` | method pointer + instance |
| Handler | `void get(const Rest::Request&, Http::ResponseWriter)` | second arg is the response handle |
| Path param | `req.param(":id").as<int>()` | name includes the leading colon |
| Query param | `req.query().get("page")` | `Optional<std::string>`, use `.value_or` |
| Header | `req.headers().getRaw("Authorization")` | `Optional<std::string>` |
| Body | `req.body()` | `std::string` copy of the payload |
| Send | `res.send(Http::Code::Ok, body, MIME(Application, Json));` | or `MIME(Text, Plain)` |
| Stream | `auto s = res.stream(Http::Code::Ok); s << "x" << flush;` | chunked response |
| Endpoint | `Http::Endpoint server(Address("0.0.0.0", Port(8080)));` | `.init(opts)`, `.setHandler(...)`, `.start()` |
| Threads | `Http::Endpoint::options().threads(4)` | worker-thread count |
| Wrapper handler | `class Gate : public Http::Handler { HTTP_PROTOTYPES(Gate) ... }` | middleware substitute |

## Deliberately missing

- No JSON library, ORM, query builder, migrations, or DB connection pool.
- No validation, authentication, session, CSRF, or CORS layer.
- No middleware chain — `Http::Handler` wrappers are the only interception point.
- No coroutines/awaitables; async is `Pistache::Async` promises or your own thread pool.
- No HTTP/2, no built-in TLS front, no static-file serving, no test harness, no OpenAPI.

## Pitfalls worth internalizing

- **Respond exactly once.** `ResponseWriter::send` (or `stream`) consumes the writer; calling it twice or forgetting it on an error path hangs the connection until timeout. Use early returns consistently.
- **`param` names need the colon.** `req.param(":id")` matches route `:id`; `req.param("id")` returns nothing.
- **`as<int>()` throws on bad conversions.** A route `:id` matches any segment, so `/products/abc` reaches the handler; guard conversion and return 400.
- **Header/query accessors return `Optional`.** Dereferencing without `value_or`/`isEmpty()` check is undefined; missing headers are the common case for auth.
- **Thread pool is the concurrency model.** Each handler blocks one worker; `threads(4)` means four slow queries queue everything else. Keep handlers short, offload to your own pool, and make shared repositories thread-safe.
- **TLS is an infrastructure concern.** Terminate HTTPS at nginx/Traefik and bind Pistache to localhost or a private network.
- **0.0.x API drift.** Endpoint options, CMake target names, and handler glue changed across releases; pin a version and follow its examples, not stale blog posts.
- **Shutdown is manual.** `start()` returns; wire SIGINT/SIGTERM to `shutdown()` or orchestrators will kill in-flight requests.
- **Fragmented ecosystem.** Fewer examples than Crow or Drogon; expect to read the headers for anything beyond routing and `send`.
