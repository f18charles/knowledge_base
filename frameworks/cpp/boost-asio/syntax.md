---
title: Boost.Asio Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://www.boost.org/doc/libs/latest/doc/html/boost_asio.html
  - https://think-async.com/Asio/
  - https://github.com/chriskohlhoff/asio
tags: [frameworks, cpp, boost-asio, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Boost.Asio — syntax

Boost.Asio (or standalone Asio) is a **low-level asynchronous I/O library, not a web framework and not MVC**. It provides execution contexts (`io_context`), timers, sockets, buffers, stream operations, strands, and a completion-token model supporting callbacks, futures, and C++20 coroutines (`awaitable` + `co_await`). Routing, HTTP parsing, validation, persistence, and middleware do not exist here — you compose them from Asio primitives or add Boost.Beast for HTTP/WebSocket. The namespace is `boost::asio::` in Boost builds and `asio::` in standalone builds.

## Brief history / versions

- **2003–2005** — Christopher Kohlhoff designs Asio as a portable async I/O library (Windows IOCP, POSIX epoll/kqueue/select behind one API); accepted into Boost in 2006.
- **Boost 1.35 (2008)** — Asio ships with Boost: `io_service`, handlers, timers, TCP/UDP sockets, SSL.
- **2011–2019** — Standalone Asio; `io_context` rename, executor model, `dynamic_buffer`, `use_future`.
- **1.20+ / Boost 1.78+ (2021–2022)** — C++20 coroutines: `awaitable<T>`, `co_spawn`, `use_awaitable`, `this_coro::executor`, `awaitable_operators`; cancellation signals.
- **Boost 1.8x (current line, Asio 1.28–1.30)** — `any_io_executor`, `deferred`, `as_tuple`, `experimental::channel`, composed-operation and TLS improvements; C++11 minimum, C++20 for coroutines.

## Feature overview

**Execution and composition**
- `io_context` (or `thread_pool`/`system_context`) runs handlers: `run()`, `run_for()`, `poll()`, `stop()`, `restart()`, `executor_work_guard`
- Completion tokens: callbacks, `use_future`, `use_awaitable`, `deferred`, `as_tuple`, `redirect_error`; per-operation cancellation
- `strand<Executor>` serializes handlers without locks; `bind_executor`, `dispatch`, `post`, `defer`
- C++20: `awaitable<T>`, `co_spawn(executor, awaitable, token)`, `co_await op(args..., use_awaitable)`, `awaitable_operators` (`&&`, `||`)

**I/O primitives**
- `steady_timer`; `ip::tcp::acceptor`, `ip::tcp::socket`, `ip::udp::socket`, `local::stream_protocol`
- `async_read`, `async_write`, `async_read_until`, `async_read_some`, `streambuf`/`dynamic_buffer`, `async_connect`, `async_accept`
- TLS via `ssl::stream<T>` + `ssl::context`; `signal_set` for graceful shutdown
- No HTTP, WebSocket, routing, JSON, DB, or templates — Boost.Beast (HTTP/WS), Boost.JSON, etc. are separate

**Concepts you must own**
- Request parsing and dispatch (hand-written router over a request line, or Beast)
- Middleware (decorating handlers/ops), DI (pass executors/services into session objects), validation and error envelopes
- Persistence (blocking DB calls belong on a `thread_pool`; async drivers are separate libraries)
- Tests (Boost.Test/GoogleTest plus loopback sockets or in-memory `local::connect_pair`)

## Outline

- Build and bootstrap (execution context)
- TCP acceptor, sessions, and a hand-written router
- Configuration and dependency passing
- Middleware by composition
- Persistence off the I/O thread
- Validation and errors (`error_code`)
- Async with C++20 coroutines, strands, cancellation
- Testing
- Unique-syntax / API cheat sheet
- Deliberately missing
- Pitfalls worth internalizing

## Build and bootstrap (execution context)

```cmake
# CMakeLists.txt (Boost variant)
find_package(Boost 1.83 REQUIRED COMPONENTS system)
target_link_libraries(api PRIVATE Boost::asio Boost::system)
# Standalone: find_package(asio CONFIG REQUIRED); target_link_libraries(api PRIVATE asio::asio)
```

```cpp
#include <boost/asio.hpp>
#include <iostream>

int main() {
    boost::asio::io_context io;                       // event loop / handler queue
    boost::asio::steady_timer timer(io, std::chrono::seconds(1));
    timer.async_wait([](const boost::system::error_code& ec) {   // completion handler
        if (!ec) std::cout << "tick\n";
    });
    auto work = boost::asio::make_work_guard(io);     // keep run() alive with no pending I/O
    io.run();                                         // blocks, dispatches ready handlers
    // io.run_for(std::chrono::seconds(5)); io.poll(); io.stop(); io.restart();
}
```

## TCP acceptor, sessions, and a hand-written router

```cpp
#include <boost/asio/co_spawn.hpp>
#include <boost/asio/awaitable.hpp>
#include <boost/asio/detached.hpp>
#include <boost/asio/use_awaitable.hpp>
namespace asio = boost::asio;
using asio::ip::tcp;

struct Request { std::string method, target; };
struct Response { int status = 200; std::string body; };

// No router exists: map (method, target) to a coroutine handler yourself.
using Handler = std::function<asio::awaitable<Response>(const Request&)>;
using Routes  = std::unordered_map<std::string, Handler>;   // key: "GET /api/v1/products"

asio::awaitable<void> handle_client(tcp::socket socket, std::shared_ptr<Routes> routes) {
    asio::streambuf buf;
    co_await asio::async_read_until(socket, buf, "\r\n\r\n", asio::use_awaitable);
    std::istream is(&buf);
    std::string line; std::getline(is, line);         // "GET /path HTTP/1.1\r"
    std::string method, target;
    { std::istringstream ls(line); ls >> method >> target; }
    Request req{std::move(method), std::move(target)};
    if (auto it = routes->find(req.method + " " + req.target); it != routes->end()) {
        Response res = co_await it->second(req);
        std::string payload = "HTTP/1.1 " + std::to_string(res.status) + " OK\r\n"
            "Content-Type: application/json\r\nContent-Length: " +
            std::to_string(res.body.size()) + "\r\nConnection: close\r\n\r\n" + res.body;
        co_await asio::async_write(socket, asio::buffer(payload), asio::use_awaitable);
    }
    // else: write 404; loop for keep-alive in a real server
}

asio::awaitable<void> listen(tcp::acceptor& acceptor, std::shared_ptr<Routes> routes) {
    for (;;) {
        tcp::socket socket = co_await acceptor.async_accept(asio::use_awaitable);
        asio::co_spawn(acceptor.get_executor(), handle_client(std::move(socket), routes),
                       asio::detached);
    }
}
```

## Configuration and dependency passing

```cpp
// No DI container or config system: services are ordinary objects constructed at
// startup and captured by the acceptor/coroutine.
struct Config { unsigned short port = 8080; std::size_t threads = 2; };

int main() {
    Config cfg{8080, 4};
    asio::io_context io;
    tcp::acceptor acceptor(io, tcp::endpoint(tcp::v4(), cfg.port));
    auto routes = std::make_shared<Routes>();
    (*routes)["GET /healthz"] = [](const Request&) -> asio::awaitable<Response> {
        co_return Response{200, R"({"status":"ok"})"};
    };
    asio::co_spawn(io, listen(acceptor, routes), asio::detached);
    std::vector<std::thread> workers;
    for (std::size_t i = 0; i < cfg.threads; ++i)
        workers.emplace_back([&] { io.run(); });       // run() may be called from several threads
    for (auto& t : workers) t.join();
}
```

## Middleware by composition

```cpp
// "Middleware" = a function that takes a Handler and returns a Handler. Nothing is built in.
auto with_auth = [](Handler next) -> Handler {
    return [next = std::move(next)](const Request& req) -> asio::awaitable<Response> {
        // In a real service handle_client parses headers into Request first.
        if (req.target.rfind("/healthz", 0) != 0 && /* no valid bearer token */ false)
            co_return Response{401, R"({"error":"unauthenticated"})"};
        Response res = co_await next(req);
        co_return res;                                 // post-processing point (headers, metrics)
    };
};
// Install: (*routes)["GET /api/v1/me"] = with_auth(me_handler);
```

## Persistence off the I/O thread

```cpp
#include <boost/asio/experimental/channel.hpp>
#include <boost/asio/thread_pool.hpp>
#include <boost/asio/post.hpp>

asio::thread_pool db_pool(4);                          // bounded pool for blocking DB clients

// Hand the blocking call to db_pool; a channel resumes this coroutine on its executor.
asio::awaitable<std::optional<std::string>> find_product(int id) {
    using Chan = asio::experimental::channel<void(boost::system::error_code,
                                                  std::optional<std::string>)>;
    auto executor = co_await asio::this_coro::executor;
    auto results = std::make_shared<Chan>(executor, 1);   // shared: outlives early cancellation
    asio::post(db_pool, [id, results] {                   // runs on a db_pool thread
        std::optional<std::string> name = "Widget";
        // pqxx::work tx(conn); ... blocking call is fine here ...
        results->try_send({}, std::move(name));           // wakes the awaiting coroutine
    });
    co_return co_await results->async_receive(asio::use_awaitable);
}
```

## Validation and errors (`error_code`)

```cpp
// Callback style: every operation reports failure through error_code (zero = success).
timer.async_wait([](const boost::system::error_code& ec) {
    if (ec == asio::error::operation_aborted) return;  // cancelled (e.g. shutdown)
    if (ec) { /* log and recover */ }
});

// Coroutine style: use_awaitable's throwing overloads raise boost::system::system_error.
try {
    co_await asio::async_write(socket, asio::buffer(payload), asio::use_awaitable);
} catch (const boost::system::system_error& e) {
    if (e.code() != asio::error::eof) { /* log, close socket */ }
}

// Business validation is entirely yours: check the request, return an error Response.
auto it = req.target.find("id=");
if (it == std::string::npos) co_return Response{400, R"({"error":"missing id"})"};
int id = -1;
try { id = std::stoi(req.target.substr(it + 3)); }
catch (...) { co_return Response{400, R"({"error":"bad id"})"}; }
if (id <= 0) co_return Response{422, R"({"error":"id must be positive"})"};
```

## Async with C++20 coroutines, strands, cancellation

```cpp
// Strand: handlers for one connection/session run without data races on multi-thread io.
asio::strand<asio::io_context::executor_type> strand = asio::make_strand(io);
asio::co_spawn(strand, handle_client(std::move(socket), routes), asio::detached);

// Race an operation against a timeout: first wins, the loser is cancelled.
#include <boost/asio/experimental/awaitable_operators.hpp>
using namespace asio::experimental::awaitable_operators;

asio::awaitable<void> with_timeout(tcp::socket& socket) {
    asio::streambuf buf;
    asio::steady_timer timer(co_await asio::this_coro::executor, std::chrono::seconds(5));
    // std::variant<std::size_t, std::monostate>: index 0 = bytes read, 1 = timeout
    std::variant<std::size_t, std::monostate> result = co_await (
        asio::async_read_until(socket, buf, "\r\n\r\n", asio::use_awaitable) ||
        timer.async_wait(asio::use_awaitable));
}

// Graceful stop:
asio::signal_set signals(io, SIGINT, SIGTERM);
signals.async_wait([&](auto, int) { io.stop(); });     // or close acceptor + cancel sessions
```

## Testing

```cpp
// No built-in test harness: Boost.Test, GoogleTest, or Catch2. Test protocol logic by
// driving loopback sockets, or use asio::local::connect_pair to avoid ports.
#include <boost/asio/local/stream_protocol.hpp>
#include <boost/test/unit_test.hpp>

BOOST_AUTO_TEST_CASE(health_route_is_200) {
    auto routes = make_routes();
    // Pure handler unit test: run the coroutine on an io_context and inspect the Response.
    (*routes)["GET /healthz"](Request{"GET", "/healthz"});
    // Integration: bind an acceptor on port 0, read local_endpoint().port(), run the
    // server with io.run_for(2s) on a thread, and assert response bytes on a client socket.
}
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Event loop | `asio::io_context io; io.run();` | `run_for`, `poll`, `stop`, `restart` |
| Completion token | `socket.async_read_some(buf, handler)` | callback, `use_future`, `use_awaitable` |
| Timer | `asio::steady_timer t(io, 1s); t.async_wait(cb);` | resume point for timeouts/retries |
| Buffer | `asio::buffer(data, n)` | non-owning view; keep storage alive |
| Read helpers | `asio::async_read(s, asio::buffer(b), use_awaitable)` | `async_write`, `async_read_until` |
| Coroutine handler | `asio::awaitable<T> f()` + `co_await op(..., use_awaitable)` | include `awaitable.hpp`, `use_awaitable.hpp` |
| Spawn | `asio::co_spawn(executor, f(), asio::detached)` | completion token optional |
| Strand | `auto s = asio::make_strand(io);` | serializes handlers; `co_spawn(s, ...)` |
| Executor | `co_await asio::this_coro::executor` | inside an `awaitable` |
| Error handling | `const boost::system::error_code& ec` | `asio::error::eof`, `operation_aborted` |
| Blocking offload | `asio::thread_pool pool(4); asio::post(pool, fn);` | never block an `io_context` thread |
| Signal handling | `asio::signal_set sigs(io, SIGINT); sigs.async_wait(cb);` | graceful shutdown |
| HTTP/WebSocket | Boost.Beast (`boost::beast::http::...`) | not part of Asio |

## Deliberately missing

- No HTTP server/client, request/response objects, routing, or MVC layer — use Boost.Beast or write parsing yourself.
- No middleware, dependency-injection, configuration, validation, or session/auth library.
- No database, ORM, or async DB driver; blocking clients must be isolated on a `thread_pool`.
- No coroutine runtime beyond the integration: C++20 `awaitable` needs your own top-level `co_spawn` and shutdown design.
- No test framework, logging, metrics, or code generation.

## Pitfalls worth internalizing

- **Every async operation needs its buffer alive.** `asio::buffer(std::string)` on a temporary that dies before completion causes use-after-free; keep buffers as members or coroutine locals that live across the `co_await`.
- **Handlers run on arbitrary `run()` threads.** Two handlers for the same connection can run concurrently when several threads call `run()`; serialize session state with a strand or confine sessions to one thread.
- **`io.run()` returns when there is no work.** Outstanding async operations keep it alive; `work_guard` keeps it alive without any. Forgetting both makes the server exit immediately.
- **`use_future::get()` blocks the calling thread.** In a coroutine on an `io_context` thread, waiting on a future defeats async and can deadlock single-threaded loops; use channels or async clients.
- **`co_spawn(..., detached)` hides exceptions.** A throwing coroutine silently dies; use a completion handler that logs, or catch inside the coroutine.
- **Shutdown must cancel operations.** `io.stop()` abandons pending handlers without running them; close the acceptor and sockets first so handlers see `operation_aborted` and clean up.
- **Asio is not a framework.** Plan for routing, HTTP parsing, auth, validation, and DB integration up front; otherwise you rebuild a worse web framework, or should have chosen Beast, Drogon, or Crow.
- **Error codes vs exceptions depend on the token.** Callback forms deliver `error_code` and never throw; `use_awaitable` throws `system_error` unless paired with `redirect_error(use_awaitable, ec)`. Be consistent.
- **Standalone vs Boost namespace drift.** Pick `asio::` or `boost::asio::` per project; mixing headers leads to confusing template errors.
