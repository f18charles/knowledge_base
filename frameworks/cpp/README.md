# C++ — frameworks

C++ has no single dominant web framework: teams often build on lower-level libraries (Boost.Asio) or use one of several small, high-performance HTTP frameworks. Qt is the major cross-platform application framework, and POCO is a broader utility/network library with web pieces.

## What each framework is mostly for

| Framework | Mostly for | Notes |
|---|---|---|
| Drogon | High-performance HTTP/WebSocket APIs and microservices | Fast, non-blocking event loop (epoll/kqueue), ORM, routing, filters, templates; most feature-complete C++ web framework |
| Crow | Small/fast JSON APIs and microservices | Header-only, Flask-like routing, C++17, middleware; lighter feature set |
| Pistache | RESTful HTTP APIs with a clean C++ API | Handler-oriented REST framework; current master uses libevent/RapidJSON |
| POCO | Broader C++ app/server toolkit (HTTP server/client, JSON, SQL, logging) | Modular libraries; heavier and more traditional C++ style |
| Boost.Asio | Low-level async networking / custom protocol servers and gateways | Not a web framework — a composable async I/O foundation (standalone Asio or Boost) |
| Qt | Cross-platform desktop/mobile/embedded GUIs and apps (C++ + QML/JS) | Not a backend web framework; huge SDK, signals/slots, QML/JS UI layer |

## Popularity and employability

**Ranked (most → least):**

1. **Qt** — by far the most used/employable C++ "framework" overall, but in desktop/embedded/automotive/industrial, not backend web.
2. **Boost.Asio** — extremely widely used and highly employable in C++ systems/networking roles; it's the foundation many servers build on.
3. **POCO** — established in enterprise/industrial C++ codebases; moderate job mentions.
4. **Drogon** — the most recognized name among C++ web frameworks; niche but growing in high-performance API roles.
5. **Pistache** — known in REST/C++ circles; limited adoption.
6. **Crow** — popular for small projects/learning; rare in hiring.

**Employability note:** C++ backend job ads rarely ask for a specific web framework; they ask for C++, networking, Boost/Asio, multithreading, and performance skills. Frame Drogon/Crow/Pistache as web-layer experience atop that foundation.

## Learning curve (hardest → easiest)

1. **Qt** — massive SDK (widgets, QML/JS, signals/slots, model/view, build system, deployment); steepest by far.
2. **Boost.Asio** — asynchronous I/O model, callbacks/coroutines/executors, strand/lifetime reasoning; conceptually hard even for experienced C++ devs.
3. **POCO** — large modular API surface, traditional OOP patterns, separate libraries to wire up.
4. **Drogon** — event loop, controllers/filters, ORM and config; manageable if you know network programming, but the async model and C++ build setup add friction.
5. **Pistache** — handler-style REST API is simple, but build/dependency setup and limited docs add effort.
6. **Crow** — Flask-like routes and middleware, header-only; quickest to get running.

## Best overall

**For C++ backend web services: Drogon.** Reasons it is chosen most among C++ web frameworks: it's the most complete and performant option (built-in ORM, filters, WebSocket/SSE, templates, non-blocking event loop), has the most active project and examples, and avoids the "assemble yourself" burden of Crow/Pistache.

**For systems/networking roles: Boost.Asio** — the most employable and reusable foundation when you're building the protocol layer, gateway, or proxy yourself.

**Qt** is the best overall choice for cross-platform GUI/embedded applications, not web backends; **POCO** for established toolkit-heavy codebases; **Crow/Pistache** for small services or where minimal dependencies matter.
