---
title: POCO Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://pocoproject.org/
  - https://docs.pocoproject.org/
  - https://github.com/pocoproject/poco
tags: [frameworks, cpp, poco, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# POCO — syntax

POCO (POrtable COmponents) is a modular C++ application framework, not a single web framework: `Poco::Net::HTTPServer` sits on top of a thread-pool `TCPServer`, `Poco::Util::ServerApplication` supplies config files, CLI options, logging, and signal handling, `Poco::Data::Session` provides a DB-API-style SQL layer, and sibling libraries cover JSON, XML, crypto, JWT, Redis, MongoDB, and Zip. Web code is written by subclassing `HTTPRequestHandler`, returning new handlers from an `HTTPRequestHandlerFactory`, and writing to `HTTPServerResponse` streams. Below: POCO 1.13 naming (`Poco::` namespace, `SharedPtr`/`AutoPtr`, `Data::Session`).

## Brief history / versions

- **2004–2005** — Created at Applied Informatics (Günter Obiltschnig) as a commercial-friendly C++ alternative to .NET/Java class libraries; open-sourced under the Boost Software License.
- **1.4–1.7** — `Net` (HTTP/HTTPS, FTP, SMTP, POP3), `Data` (Session/RecordSet; SQLite/MySQL/PostgreSQL/ODBC), `Util` (`ServerApplication`, options, config), `Crypto`, `Zip`, `XML`, `JSON`; C++11 modernization begins.
- **1.8–1.12** — WebSockets, JWT, MongoDB, Redis clients, C++14 baseline, OpenSSL 3 support.
- **1.13 (current line)** — Prometheus metrics library, networking/Data fixes, modular shared or static libraries (`PocoFoundation`, `PocoNet`, `PocoUtil`, `PocoData`, ...); C++14 baseline.

## Feature overview

**Web and networking (`Poco::Net`)**
- `HTTPServer` + `ServerSocket` + `HTTPServerParams` (`maxThreads`, `maxQueued`, keep-alive, timeouts)
- `HTTPRequestHandler::handleRequest(req, res)`, `HTTPRequestHandlerFactory::createRequestHandler(req)`, chunked streams via `res.send()`
- `HTTPClientSession`/`HTTPSClientSession` for outbound calls, `WebSocket`, `SecureServerSocket` + `Context` for TLS
- No router, path templates, or middleware chain — you dispatch on `req.getURI()` yourself

**Platform services (`Util`, `Foundation`)**
- `ServerApplication` (`initialize`, `defineOptions`, `main`, `waitForTerminationRequest`, `POCO_SERVER_MAIN`)
- `LayeredConfiguration` (defaults, config file, env, CLI overrides), `OptionSet`, `HelpFormatter`
- Logging (`Poco::Logger`, `LogStream`), `NotificationCenter`/`NotificationQueue`, `Timer`, `ThreadPool`, `Activity`

**Data and serialization**
- `Poco::Data::Session`/`SessionPool`, `Statement`, manipulators `into`, `use`, `now`; connectors for PostgreSQL, MySQL, SQLite, ODBC
- `Poco::JSON::Object`/`Array`/`Parser`/`Stringifier`, `Poco::Dynamic::Var`
- `Poco::JWT`, `Poco::Crypto`, `Poco::Redis`, `Poco::MongoDB`, `Poco::Prometheus` (1.13)

## Outline

- Build and bootstrap with `ServerApplication`
- Request handlers and routing
- Configuration and dependency wiring
- Middleware (handler decoration)
- Persistence with `Poco::Data` and JSON
- Validation and error responses
- Async, threading, and timers
- Testing
- Unique-syntax / API cheat sheet
- Deliberately missing
- Pitfalls worth internalizing

## Build and bootstrap with `ServerApplication`

```cmake
# CMakeLists.txt
find_package(Poco REQUIRED COMPONENTS Foundation Net Util Data DataPostgreSQL)
target_link_libraries(api PRIVATE Poco::Net Poco::Util Poco::Data Poco::DataPostgreSQL)
```

```cpp
#include <Poco/Net/HTTPServer.h>
#include <Poco/Net/ServerSocket.h>
#include <Poco/Util/ServerApplication.h>
#include <Poco/Util/Option.h>
#include <Poco/Util/OptionSet.h>

class ApiServer : public Poco::Util::ServerApplication {
protected:
    void initialize(Poco::Util::Application& self) override {
        loadConfiguration();                 // --config=file, or ./ApiServer.properties
        ServerApplication::initialize(self);
    }
    void defineOptions(Poco::Util::OptionSet& options) override {
        ServerApplication::defineOptions(options);
        options.addOption(Poco::Util::Option("port", "p", "HTTP port")
                              .argument("port").binding("http.port"));
    }
    int main(const std::vector<std::string>&) override {
        Poco::Net::HTTPServerParams::Ptr params = new Poco::Net::HTTPServerParams;
        params->setMaxQueued(100);
        params->setMaxThreads(config().getInt("http.maxThreads", 16));
        params->setKeepAlive(true);

        Poco::Net::ServerSocket socket(config().getInt("http.port", 8080));
        Poco::Net::HTTPServer server(new ApiHandlerFactory, socket, params);
        server.start();
        waitForTerminationRequest();         // SIGINT/SIGTERM
        server.stop();
        return Poco::Util::Application::EXIT_OK;
    }
};
POCO_SERVER_MAIN(ApiServer)
```

## Request handlers and routing

```cpp
#include <Poco/Net/HTTPRequestHandler.h>
#include <Poco/Net/HTTPRequestHandlerFactory.h>
#include <Poco/Net/HTTPServerRequest.h>
#include <Poco/Net/HTTPServerResponse.h>

class HealthHandler : public Poco::Net::HTTPRequestHandler {
public:
    void handleRequest(Poco::Net::HTTPServerRequest& req,
                       Poco::Net::HTTPServerResponse& res) override {
        res.setStatus(Poco::Net::HTTPResponse::HTTP_OK);
        res.setContentType("application/json");
        res.send() << R"({"status":"ok"})";  // send() commits headers and returns body stream
    }
};

class ApiHandlerFactory : public Poco::Net::HTTPRequestHandlerFactory {
public:
    Poco::Net::HTTPRequestHandler* createRequestHandler(
        const Poco::Net::HTTPServerRequest& req) override {
        const std::string uri = req.getURI();
        if (uri == "/healthz") return new HealthHandler;
        if (uri.rfind("/api/v1/products", 0) == 0) return new ProductHandler(repo_);
        return nullptr;                      // POCO answers 404 Not Found
    }
private:
    ProductRepo repo_{"host=localhost dbname=shop user=shop password=secret"};
};
```

## Configuration and dependency wiring

```cpp
// LayeredConfiguration: code defaults < config file < environment < CLI options.
auto& cfg = Poco::Util::Application::instance().config();
std::string dbUrl = cfg.getString("db.url", "host=localhost dbname=shop");
int  maxThreads    = cfg.getInt("http.maxThreads", 16);
bool enableMetrics = cfg.getBool("metrics.enabled", false);

// No DI container: construct long-lived objects in ServerApplication (or a factory
// that owns them) and pass them into handlers/factories explicitly.
// Poco::SharedPtr / Poco::AutoPtr are the project's reference-counted smart pointers.
```

## Middleware (handler decoration)

```cpp
// POCO has no middleware pipeline. A handler that wraps another handler is the idiom;
// the factory owns the chain and returns the outermost pointer.
class AuthGuard : public Poco::Net::HTTPRequestHandler {
public:
    explicit AuthGuard(Poco::Net::HTTPRequestHandler* inner) : inner_(inner) {}
    ~AuthGuard() override { delete inner_; }

    void handleRequest(Poco::Net::HTTPServerRequest& req,
                       Poco::Net::HTTPServerResponse& res) override {
        if (req.get("Authorization", "").rfind("Bearer ", 0) != 0) {
            res.setStatus(Poco::Net::HTTPResponse::HTTP_UNAUTHORIZED);
            res.setContentType("application/json");
            res.send() << R"({"error":"unauthenticated"})";
            return;                          // inner handler (and its lifetime) ends here
        }
        inner_->handleRequest(req, res);
    }
private:
    Poco::Net::HTTPRequestHandler* inner_;
};
```

## Persistence with `Poco::Data` and JSON

```cpp
#include <Poco/Data/Session.h>
#include <Poco/Data/SessionPool.h>
#include <Poco/Data/PostgreSQL/Connector.h>
#include <Poco/Data/RecordSet.h>
using namespace Poco::Data::Keywords;

// Register once at startup, then keep one SessionPool for the process.
Poco::Data::PostgreSQL::Connector::registerConnector();
Poco::Data::SessionPool pool("PostgreSQL",
    "host=localhost dbname=shop user=shop password=secret", 4, 16, 60);

// borrow one pooled connection per unit of work
Poco::Data::Session session = pool.get();
std::string name; int priceCents = 0;
session << "SELECT name, price_cents FROM products WHERE id = ?",
           into(name), into(priceCents), use(productId), now;   // `now` executes

// multi-row: RecordSet over a Statement
Poco::Data::Statement select(session);
select << "SELECT id, name FROM products ORDER BY id LIMIT 20";
Poco::Data::RecordSet rs(select);
select.execute();

// JSON straight to the socket
Poco::JSON::Object out;
out.set("name", name);
out.set("price_cents", priceCents);
res.setContentType("application/json");
out.stringify(res.send());
```

## Validation and error responses

```cpp
// Poco::JSON::Parser for input; check via Dynamic::Var; setStatus for errors.
try {
    Poco::JSON::Parser parser;
    auto parsed = parser.parse(req.stream());
    auto obj = parsed.extract<Poco::JSON::Object::Ptr>();
    if (!obj->has("name") || obj->getValue<std::string>("name").empty()) {
        res.setStatus(Poco::Net::HTTPResponse::HTTP_UNPROCESSABLE_ENTITY);
        res.setContentType("application/json");
        Poco::JSON::Object err;
        err.set("code", "VALIDATION_FAILED");
        err.set("field", "name");
        err.stringify(res.send());
        return;
    }
} catch (const Poco::Exception&) {
    res.setStatus(Poco::Net::HTTPResponse::HTTP_BAD_REQUEST);
    res.setContentType("application/json");
    res.send() << R"({"code":"INVALID_JSON"})";
    return;
}
// Catch Poco::Data::DataException around DB work -> HTTP_INTERNAL_SERVER_ERROR;
// never leak exception text to clients.
```

## Async, threading, and timers

```cpp
// Concurrency is the HTTPServer thread pool. Handlers block their thread — keep
// work short or hand it to a Poco::ThreadPool you size and own.
Poco::ThreadPool pool("workers", 4, 32, 60);           // min 4, max 32, idle 60s
Poco::RunnableAdapter<MetricsJob> task(job);           // wraps job.refresh() as Runnable
pool.start(task);                                      // runs on a pool thread

// Outbound calls with explicit timeouts
Poco::Net::HTTPClientSession upstream("inventory.internal", 8080);
upstream.setTimeout(Poco::Timespan(2, 0));             // 2s read timeout
Poco::Net::HTTPRequest getReq(Poco::Net::HTTPRequest::HTTP_GET, "/stock/42");
upstream.sendRequest(getReq);
Poco::Net::HTTPResponse upRes;
std::istream& in = upstream.receiveResponse(upRes);

// Timers: callback runs on a dedicated timer thread
Poco::Timer timer(0, 30 * 1000 * 1000);                // delay 0, every 30s
timer.start(Poco::TimerCallback<MetricsJob>(job, &MetricsJob::refresh));
```

## Testing

```cpp
// POCO's own tests use CppUnit (Poco::CppUnit); integration tests can use
// HTTPClientSession against a server started on an ephemeral port.
#include <Poco/Net/HTTPClientSession.h>

int main() {
    // start HTTPServer on ServerSocket(0) in-process, read back socket.address().port()
    Poco::Net::HTTPClientSession client("127.0.0.1", port);
    Poco::Net::HTTPRequest req(Poco::Net::HTTPRequest::HTTP_GET, "/healthz");
    client.sendRequest(req);
    Poco::Net::HTTPResponse res;
    std::istream& body = client.receiveResponse(res);
    assert(res.getStatus() == Poco::Net::HTTPResponse::HTTP_OK);
    // stop server
}
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| App main | `POCO_SERVER_MAIN(ApiServer)` | expands to `main`; use `ServerApplication` hooks |
| Options | `options.addOption(Poco::Util::Option("port","p","...").binding("http.port"))` | CLI, config file, env merge in `config()` |
| Server | `Poco::Net::HTTPServer server(new Factory, ServerSocket(port), params);` | `.start()`, `.stop()` |
| Thread pool | `params->setMaxThreads(16); params->setMaxQueued(100);` | `HTTPServerParams` |
| Handler | `void handleRequest(HTTPServerRequest&, HTTPServerResponse&)` | subclass `HTTPRequestHandler` |
| Factory | `HTTPRequestHandler* createRequestHandler(const HTTPServerRequest&)` | `nullptr` → 404; URI dispatch is manual |
| Response | `res.setStatus(HTTPResponse::HTTP_OK); res.send() << body;` | `send()` commits headers |
| JSON | `Poco::JSON::Object o; o.set("k", v); o.stringify(os);` | `Poco::JSON::Parser` to read |
| SQL | `session << "SELECT ... WHERE id = ?", into(x), use(id), now;` | `now` executes; `RecordSet` for rows |
| Pool | `Poco::Data::SessionPool pool("PostgreSQL", connStr, 4, 16, 60);` | `.get()` returns a `Session` |
| TLS | `SecureServerSocket` + `Poco::Net::Context` | or terminate at a proxy |
| Timer | `Poco::Timer t(0, intervalUs); t.start(callback);` | dedicated timer thread |
| Signal wait | `waitForTerminationRequest()` | blocks until SIGINT/SIGTERM |

## Deliberately missing

- No router, path-parameter templates, or middleware/filter pipeline — URI dispatch and handler decoration are application code.
- No built-in validation, sessions, authentication, CSRF, or CORS framework; `Poco::Net` has HTTP auth primitives but no web security layer.
- No ORM or migration tool; `Poco::Data` is a SQL/RecordSet layer (`ActiveRecord` is a separate optional library).
- No HTTP/2 server, no coroutine/awaitable I/O, no async handler API; threads + blocking sockets are the model.
- No DI container or app-specific test framework (CppUnit is bundled for library tests).

## Pitfalls worth internalizing

- **Returning a handler transfers ownership.** The server deletes the `HTTPRequestHandler` returned by the factory after the request. Wrapping handlers must own and delete their inner pointer exactly once; leaking or double-deleting is easy.
- **The factory is called per request.** Keep it cheap; never open a DB session or do heavy work in `createRequestHandler`. Share repositories via the factory.
- **`res.send()` is one-shot and commits headers.** Set status and content type before calling it; writing to the response after it goes out of scope is undefined.
- **Thread-per-request is bounded by `maxThreads` + `maxQueued`.** Long handlers or slow upstream calls saturate the pool; excess connections are rejected, not queued indefinitely.
- **`Session` is not thread-safe.** Borrow one from the pool per unit of work and return it promptly; sharing a `Session` across threads corrupts protocol state.
- **`Poco::Data` placeholders differ by connector** (`?` for most); `into`/`use` order matters and mismatches fail at runtime.
- **JSON parsing throws `Poco::Exception`.** Uncaught exceptions inside `handleRequest` produce a 500 with no body; wrap input parsing and DB calls.
- **POCO is many libraries.** Link only what you use (`PocoFoundation`, `PocoNet`, `PocoUtil`, `PocoData...`); pulling all of POCO bloats binaries and build times.
