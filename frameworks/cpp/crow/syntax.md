---
title: Crow Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://crowcpp.org/master/
  - https://github.com/CrowCpp/Crow
  - https://crowcpp.org/master/getting_started/setup/
tags: [frameworks, cpp, crow, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Crow — syntax

Crow is a header-only C++ microframework with a Flask-shaped API: a `crow::SimpleApp`, route macros with typed path parameters, handlers that return responses or JSON values, and compile-time-composed middleware. It covers HTTP/1.1 parsing, routing, JSON, Mustache templates, WebSockets, multipart, and optional TLS/compression/CORS — and deliberately leaves persistence, validation, and authentication to libraries you choose. Modern Crow (v1.x) requires C++17 and uses `asio` (standalone or Boost.Asio) as its only mandatory networking dependency.

## Brief history / versions

- **2012–2020** — Crow starts as a single-header C++ microframework by "ipkn"; `crow_all.h` and `CROW_ROUTE` define its Flask-like style.
- **2021–2022 — 1.0** — Maintenance moves to the CrowCpp organization: modular headers, CMake package, tests, documented v1 API.
- **1.1** — Blueprints for route groups, improved middleware and WebSocket support.
- **1.2+ (current line)** — C++17 baseline, cleaner `crow::json`/`crow::response` APIs, built-in CORS handler, `"POST"_method` literals; old code using `crow::HTTPMethod::POST` maps to the same enum.

## Feature overview

**Routing**
- `CROW_ROUTE(app, "/path/<int>")` with typed params (`<int>`, `<uint>`, `<double>`, `<string>`, `<path>`); handler arity must match
- `.methods("GET"_method, "POST"_method)` or `crow::HTTPMethod::Post`
- `CROW_BP_ROUTE(blueprint, ...)` + `register_blueprint`, `CROW_CATCHALL_ROUTE` for fallbacks

**Middleware and context**
- Struct with `before_handle(req, res, ctx)` / `after_handle(...)` and a `struct context` per request
- `crow::App<AuthMW, CorsMW>` composes middleware at compile time; `app.get_context<MW>(req)` reads state

**Data, views, realtime**
- `crow::json::wvalue` (build), `crow::json::read` (parse), `crow::mustache` templates, multipart parsing
- `CROW_WEBSOCKET_ROUTE(app, "/ws")` with chained `.onopen/.onmessage/.onclose`
- No ORM or DB driver — bring sqlite3, libpqxx, MongoDB driver, or your own repository layer

**Ops**
- `app.port(8080).bindaddr("0.0.0.0").multithreaded().concurrency(8).run()`; `run_async()` / `stop()`
- `app.ssl_file(cert, key)`, `app.use_compression(...)`, `crow::CORSHandler` in recent v1.x; no validation/auth library

## Outline

- Build and bootstrap
- Routing, path parameters, blueprints
- Middleware and per-request context (config/DI pattern)
- Persistence and data access
- Validation and error handling
- Async, threading, and streaming
- Testing
- Unique-syntax / API cheat sheet
- Deliberately missing
- Pitfalls worth internalizing

## Build and bootstrap

```cpp
// CMake: add_subdirectory(crow) or find_package(Crow REQUIRED)
//        target_link_libraries(api PRIVATE Crow::Crow)

#include <crow.h>

int main() {
    crow::SimpleApp app;
    CROW_ROUTE(app, "/healthz")([] { return crow::response(200, "ok"); });

    app.port(8080)
       .bindaddr("0.0.0.0")
       .multithreaded()                // thread pool, default = hardware_concurrency
       .run();                         // blocking; run_async() keeps control
}
```

## Routing, path parameters, blueprints

```cpp
// Typed path parameters: handler args follow the order of <...> segments
CROW_ROUTE(app, "/api/v1/products/<int>")
([](int id) {
    if (id <= 0) return crow::response(400, "invalid id");
    crow::json::wvalue body;
    body["id"] = id;
    return crow::response(200, body);            // JSON with 200
});

CROW_ROUTE(app, "/api/v1/products")
.methods("POST"_method)                          // or crow::HTTPMethod::Post
([](const crow::request& req) {
    auto body = crow::json::read(req.body);
    if (!body) return crow::response(400, "invalid JSON");
    crow::json::wvalue out;
    out["name"] = std::string((*body)["name"].s());   // rvalue accessors: .s() .i() .b()
    return crow::response(201, out);
});

// Blueprint = reusable route group with its own prefix/version
crow::Blueprint products("api", "v1");           // URLs start at /api/v1
CROW_BP_ROUTE(products, "/products/<int>")([](int id) {
    return crow::response(200, "product " + std::to_string(id));
});
// in main: app.register_blueprint(products);
```

## Middleware and per-request context (config/DI pattern)

```cpp
struct AuthMiddleware {
    struct context { std::string subject; };     // per-request state, no globals

    void before_handle(const crow::request& req, crow::response& res, context& ctx) {
        auto token = req.get_header_value("Authorization");
        if (token.empty()) {
            res.code = 401;
            res.write("{\"error\":\"unauthenticated\"}");
            res.end();                           // ending here short-circuits the route
            return;
        }
        ctx.subject = token.substr(7);           // stand-in for real JWT validation
    }
    void after_handle(const crow::request&, crow::response&, context&) {}   // metrics, headers
};

// Middleware is part of the app type; there is no runtime DI container.
crow::App<AuthMiddleware> app;

CROW_ROUTE(app, "/api/v1/me")([](const crow::request& req) {
    auto& ctx = app.get_context<AuthMiddleware>(req);
    crow::json::wvalue out;
    out["subject"] = ctx.subject;
    return crow::response(200, out);
});
// Config: plain C++ values loaded from env/file and passed to repositories.
```

## Persistence and data access

```cpp
// Crow has no data layer. Wrap your chosen client behind a repository; sketch with libpqxx.
#include <pqxx/pqxx>

class ProductRepo {
public:
    explicit ProductRepo(std::string conn) : conn_(std::move(conn)) {}
    pqxx::connection& connection() { return conn_; }
private:
    pqxx::connection conn_;                      // one per worker thread in real code
};

CROW_ROUTE(app, "/api/v1/products/<int>").methods("GET"_method)
([&repo](int id) {
    try {
        pqxx::work tx(repo.connection());
        auto row = tx.exec_params("SELECT id, name FROM products WHERE id = $1", id);
        if (row.empty()) return crow::response(404, "not found");
        crow::json::wvalue out;
        out["id"] = row[0]["id"].as<int>();
        out["name"] = row[0]["name"].as<std::string>();
        return crow::response(200, out);
    } catch (const std::exception& e) {
        return crow::response(500, std::string("db error: ") + e.what());
    }
});
```

## Validation and error handling

```cpp
// No validator abstraction: parse, check, return your error envelope.
CROW_ROUTE(app, "/api/v1/orders").methods("POST"_method)
([](const crow::request& req) {
    auto body = crow::json::read(req.body);
    auto fail = [](int code, std::string msg) {
        crow::json::wvalue err;
        err["code"] = code;
        err["message"] = std::move(msg);
        return crow::response(code, err);
    };
    if (!body) return fail(400, "body must be JSON");
    const auto& b = *body;
    if (!b.has("items") || b["items"].t() != crow::json::type::List || b["items"].lo().empty())
        return fail(422, "items must be a non-empty list");
    return crow::response(201);
});

CROW_CATCHALL_ROUTE(app)([] { return crow::response(404, "no such route"); });
```

## Async, threading, and streaming

```cpp
// Handlers are synchronous per request; concurrency comes from the thread pool.
app.multithreaded().concurrency(8);              // cap worker threads to DB pool size

// Streaming: return an incomplete response and finish it from another thread.
CROW_ROUTE(app, "/events")([] {
    crow::response res;
    res.set_header("Content-Type", "text/event-stream");
    res.write("data: hello\n\n");
    std::thread([res = std::move(res)]() mutable {   // move handle into worker
        std::this_thread::sleep_for(std::chrono::seconds(1));
        res.write("data: world\n\n");
        res.end();                                    // flushes and closes the stream
    }).detach();
    return res;
});
```

## Testing

```cpp
// Unit-test handler logic as ordinary functions; Crow ships no test harness.
static crow::response list_products(const ProductRepo& repo) { /* ... */ }

TEST(Products, ListsOk) {                        // Catch2 / GoogleTest
    EXPECT_EQ(list_products(fake_repo).code, 200);
}

// Integration: start the app asynchronously, hit it with an HTTP client, stop it.
crow::SimpleApp app;
CROW_ROUTE(app, "/ping")([] { return crow::response(200, "pong"); });
app.port(18080).multithreaded();
auto future = app.run_async();                   // std::future<void>
// ... GET http://127.0.0.1:18080/ping with cpp-httplib / curl / your test client ...
app.stop();
future.wait();
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| App object | `crow::SimpleApp app;` | use `crow::App<MW...>` with middleware |
| Route | `CROW_ROUTE(app, "/p/<int>")([](int id){...})` | handler args = path params in order |
| Methods | `.methods("POST"_method)` | `"GET"_method`, `crow::HTTPMethod::Post` |
| JSON build | `crow::json::wvalue w; w["k"] = 1;` | return via `crow::response(code, w)` |
| JSON parse | `auto v = crow::json::read(req.body);` | `std::optional<rvalue>`; `(*v)["k"].s()` |
| Response | `crow::response(201, "text")` | `res.code`, `res.set_header`, `res.body` |
| Blueprint | `crow::Blueprint bp("api","v1");` | `CROW_BP_ROUTE(bp, "/x")`, then `register_blueprint` |
| Middleware | `before_handle`/`after_handle` + `struct context` | `app.get_context<MW>(req)` |
| WebSocket | `CROW_WEBSOCKET_ROUTE(app, "/ws").onmessage(...)` | chain `.onopen/.onmessage/.onclose` |
| Template | `crow::mustache::load("f.html").render(ctx)` | Mustache context |
| Stream | `res.write(chunk); res.end();` | incremental body |
| Static files | Custom route + file read, or front with nginx | no directory-serving helper |

## Deliberately missing

- No ORM, query builder, migrations, or connection pool — persistence is whatever library you add (libpqxx, sqlite3, MongoDB driver).
- No validation, session, auth, or CSRF library beyond optional CORS/compression helpers.
- No HTTP/2 or HTTP/3; HTTP/1.1 only, often behind nginx for TLS termination.
- No async/await or coroutine handler API — handlers block a pool thread.
- No DI/configuration framework, test harness, or OpenAPI generator.

## Pitfalls worth internalizing

- **Compile-time middleware order matters.** `crow::App<A, B>` runs `before_handle` A→B and `after_handle` B→A; changing template order changes auth/logging behavior.
- **Middlewares apply to every route** on the app; enforce auth at a blueprint or reverse-proxy level if only some paths need it.
- **Blocking handlers exhaust the pool.** One slow DB call ties up a worker thread; a few concurrent slow calls and new requests queue behind them. Size `.concurrency()` to your DB pool and move long I/O off the request thread.
- **Capture lifetime in `CROW_ROUTE` lambdas.** The lambda lives for the app's lifetime; capturing locals by reference from `main` scope dangles. Capture values or references to objects that outlive the app.
- **Streaming handlers need the response object alive.** Move the response into the worker thread and do not touch it elsewhere afterward.
- **JSON accessor types are unchecked.** `rvalue::s()` on a non-string is undefined; check `.t()`/`.has()` first.
- **Header-only grows compile time** with every TU including `crow.h`; isolate server setup in one `.cpp` when builds get slow.
- **Route changes require rebuild/redeploy.** Routes are compile-time macros; only runtime config can change without recompiling.
