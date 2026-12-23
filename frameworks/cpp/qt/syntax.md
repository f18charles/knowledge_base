---
title: Qt Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://doc.qt.io/qt-6/
  - https://doc.qt.io/qt-6/qmlapplications.html
  - https://doc.qt.io/qt-6/httpserver.html
tags: [frameworks, cpp, qt, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Qt — syntax

Qt is a full cross-platform application framework — not a web framework — spanning C++ libraries (Core, Gui, Widgets, Quick, Network, Sql, Concurrent, Test, plus add-ons like HttpServer, WebSockets, MQTT) and **QML, a JavaScript-based declarative UI language** executed by the Qt QML engine. Qt 6 apps are CMake-driven (`qt_standard_project_setup`, `qt_add_executable`, `qt_add_qml_module`); C++ objects are exposed to QML via `Q_OBJECT`, `Q_PROPERTY`, `Q_INVOKABLE`, and signals, or UIs are built purely in C++ with **Qt Widgets**. Below: Qt 6.7+ idioms for C++ and QML, Qt's HTTP server module, and the C++/QML bridge.

## Brief history / versions

- **1995** — Qt 0.90 by Trolltech (Haavard Nord, Eirik Chambe-Eng): cross-platform C++ GUI toolkit; KDE adopts it in 1996; dual GPL/commercial licensing, LGPL added in the 2000s.
- **Qt 4 (2005)** — Graphics View, style sheets, meta-object/signals-slots mature; Qt Creator arrives 2009; Nokia acquires Trolltech.
- **Qt 5 (2012)** — QML and Qt Quick become the modern UI stack (scene graph, QML engine, JS bindings); Widgets remains for desktop; Qt Company spun out 2016.
- **Qt 6 (2020–2021)** — CMake-first build, `QString`/container cleanups, bindable properties, reworked graphics (RHI), 64-bit mainstream platforms, 6.2/6.5 LTS.
- **Qt 6.7–6.8 (2024)** — Qt 6.7 release, 6.8 LTS; `Qt HttpServer` add-on matures (typed `<int>`/`<arg>` routes), improved QML tooling (`qmllint`, `qmlformat`, `qmlls`), `qt_add_qml_module`/`QML_ELEMENT` as the standard bridge.

## Feature overview

**C++ application framework**
- Core: `QObject`, signals/slots, `QString`, `QList`/`QHash`, `QVariant`, `QFile`, `QJsonDocument`, `QSettings`, `QTimer`, `QThread`, `QProcess`
- Widgets: `QMainWindow`, controls, layouts, `QTableView` + model/view for classic desktop UIs
- Network: `QNetworkAccessManager`, `QTcpServer`/`QTcpSocket`, `QSslSocket`, `QWebSocket`; **Qt HttpServer** add-on (`QHttpServer`, `QHttpServerResponse`)
- Data/tools: Qt Sql (`QSqlDatabase`, `QSqlQuery`), Qt Concurrent (`QtConcurrent::run`, `QFuture`), Qt Test, WebSockets/MQTT/gRPC/Charts/3D add-ons

**QML / JavaScript (second language)**
- Declarative object tree (`Rectangle { width: 200; color: "red" }`), property bindings, states/transitions, animations
- JavaScript in expressions, signal handlers (`onClicked: { ... }`), and functions; `import QtQuick`, `QtQuick.Controls`, `QtQuick.Layouts`
- C++ ↔ QML: `Q_PROPERTY` (with NOTIFY), `Q_INVOKABLE`, signals, `QML_ELEMENT`/`QML_SINGLETON`, `qt_add_qml_module`
- Qt Quick Controls for desktop/mobile/touch; Qt Quick 3D and ShaderEffect for GPU UI

**Deliberately missing**
- No web MVC/router/filters, ORM, migrations, validation, or auth framework — `QHttpServer` is a slim router; real web backends use a web framework
- No built-in package manager (vcpkg/Conan alongside Qt installer); QML JS is not browser/Node JS (no DOM, no npm modules by default)

## Outline

- Build and bootstrap (CMake, Qt 6)
- Routing with Qt HttpServer
- Widgets, signals, and slots (C++ UI)
- Configuration, settings, and dependency wiring
- Middleware (after-request hooks)
- Persistence with Qt Sql
- Validation and error responses
- Async, threads, and timers
- QML: declarative UI and JavaScript bridge
- Testing with Qt Test
- Unique-syntax / API cheat sheet
- Deliberately missing
- Pitfalls worth internalizing
- Second language note: QML and JavaScript

## Build and bootstrap (CMake, Qt 6)

```cmake
cmake_minimum_required(VERSION 3.21)
project(ShopApp LANGUAGES CXX)
set(CMAKE_CXX_STANDARD 17)
find_package(Qt6 6.7 REQUIRED COMPONENTS Core Gui Widgets Quick Qml Network Sql HttpServer)
qt_standard_project_setup()                       # enables AUTOMOC/AUTORCC, sane defaults
qt_add_executable(shopapp main.cpp)
qt_add_qml_module(shopapp URI ShopApp VERSION 1.0 QML_FILES Main.qml)
target_link_libraries(shopapp PRIVATE Qt6::Widgets Qt6::Quick Qt6::Network Qt6::Sql Qt6::HttpServer)
```

```cpp
// main.cpp — C++ widgets bootstrap: event loop, signal/slot, window
#include <QApplication>
#include <QPushButton>
#include <QVBoxLayout>
#include <QWidget>

int main(int argc, char** argv) {
    QApplication app(argc, argv);                 // event loop + GUI setup
    QWidget window;
    auto* layout = new QVBoxLayout(&window);
    auto* button = new QPushButton("Say hello");
    layout->addWidget(button);
    QObject::connect(button, &QPushButton::clicked, &window, [&] {
        button->setText("Clicked!");              // functor slot, runs on the GUI thread
    });
    window.show();
    return app.exec();                            // event loop runs until last window closes
}
```

## Routing with Qt HttpServer

```cpp
#include <QHttpServer>
#include <QHttpServerResponse>
#include <QJsonDocument>
#include <QJsonObject>
#include <QHostAddress>

int main(int argc, char** argv) {
    QCoreApplication app(argc, argv);
    QHttpServer server;

    server.route("/healthz", [] { return QHttpServerResponse("ok"); });

    // Typed path arguments: <int>, <double>, <arg> (QString by default)
    server.route("/api/v1/products/<int>", [](int id) {
        if (id <= 0)
            return QHttpServerResponse(QHttpServerResponder::StatusCode::BadRequest,
                                       QByteArray(R"({"error":"invalid id"})"), "application/json");
        QJsonObject o{{"id", id}, {"name", "Widget"}};
        return QHttpServerResponse(QJsonDocument(o).toJson(), "application/json");
    });

    server.route("/api/v1/products", QHttpServerRequest::Method::Post,
        [](const QHttpServerRequest& req) {
            const auto doc = QJsonDocument::fromJson(req.body());
            if (!doc.isObject() || !doc.object().contains("name"))
                return QHttpServerResponse(QHttpServerResponder::StatusCode::UnprocessableEntity,
                                           QByteArray(R"({"error":"name required"})"), "application/json");
            return QHttpServerResponse(QHttpServerResponder::StatusCode::Created,
                                       QByteArray(R"({"id":1})"), "application/json");
        });

    const auto port = server.listen(QHostAddress::LocalHost, 8080);
    return port != 0 ? app.exec() : 1;
}
```

## Widgets, signals, and slots (C++ UI)

```cpp
// Signals/slots are Qt's observer mechanism: type-safe pointer-to-member connects.
class ProductForm : public QWidget {
    Q_OBJECT
    Q_PROPERTY(QString name READ name WRITE setName NOTIFY nameChanged)   // also visible to QML
public:
    QString name() const { return name_; }
    void setName(const QString& v) { if (name_ != v) { name_ = v; emit nameChanged(); } }
signals:
    void nameChanged();
private:
    QString name_;
};
// connect(edit_, &QLineEdit::textChanged, this, &ProductForm::setName);
// connect(this, &ProductForm::nameChanged, label_, [this] { label_->setText(name_); });
```

## Configuration, settings, and dependency wiring

```cpp
// QSettings persists user/app settings per platform (registry, plist, ini).
QSettings settings("Acme", "ShopApp");
const int port = settings.value("http/port", 8080).toInt();
settings.setValue("window/geometry", window.saveGeometry());

// No DI container: construct services in main and inject via constructor, or expose
// them to QML through QML_ELEMENT/QML_SINGLETON + Q_PROPERTY/Q_INVOKABLE.
QQmlApplicationEngine engine;
ProductService service(db);
engine.rootContext()->setContextProperty("productService", &service);  // 6.5+: prefer QML_ELEMENT
engine.load(QUrl("qrc:/ShopApp/Main.qml"));
```

## Middleware (after-request hooks)

```cpp
// QHttpServer has no middleware chain. Wrap handlers or use after-request handlers
// (run for every response, including errors) for headers, logging, and security.
server.addAfterRequestHandler(&server, [](const QHttpServerRequest& req,
                                          QHttpServerResponse& res) {
    res.setHeader("X-Content-Type-Options", "nosniff");
    qInfo() << req.method() << req.url().path() << res.statusCode();
});
// Per-route auth: return a 401 response before doing work, or wrap the route lambda.
```

## Persistence with Qt Sql

```cpp
#include <QSqlDatabase>
#include <QSqlQuery>
#include <QSqlError>

QSqlDatabase db = QSqlDatabase::addDatabase("QPSQL", "shop");   // QPSQL / QMYSQL / QSQLITE
db.setHostName("localhost"); db.setDatabaseName("shop");
db.setUserName("shop");       db.setPassword(qEnvironmentVariable("DB_PASSWORD"));
if (!db.open()) qFatal("db: %s", qPrintable(db.lastError().text()));

// Prepared statements with bound values (never string-concatenate input).
QSqlQuery q(db);
q.prepare("SELECT id, name, price_cents FROM products WHERE id = :id");
q.bindValue(":id", id);
if (!q.exec()) { /* map q.lastError() to 500 */ }
while (q.next()) {
    const int productId = q.value(0).toInt();
    const QString name  = q.value(1).toString();
}
// Qt Sql connections belong to the thread that created them: open per worker thread
// with a distinct connection name, or serialise access to one connection.
```

## Validation and error responses

```cpp
// Validation is manual: QJsonDocument::fromJson gives a parse error, types are QJsonValue.
QJsonParseError parseError{};
const auto doc = QJsonDocument::fromJson(req.body(), &parseError);
if (doc.isNull()) {
    return QHttpServerResponse(QHttpServerResponder::StatusCode::BadRequest,
                               QByteArray(R"({"code":"INVALID_JSON"})"), "application/json");
}
const QJsonValue name = doc.object().value("name");
if (!name.isString() || name.toString().trimmed().isEmpty()) {
    QJsonObject err{{"code", "VALIDATION_FAILED"}, {"field", "name"}};
    return QHttpServerResponse(QHttpServerResponder::StatusCode::UnprocessableEntity,
                               QJsonDocument(err).toJson(), "application/json");
}
```

## Async, threads, and timers

```cpp
// Qt is event-loop driven: never block the GUI thread. Timers and queued signals run on it.
auto* timer = new QTimer(&window);
QObject::connect(timer, &QTimer::timeout, &window, [] { qDebug() << "polling upstream"; });
timer->start(std::chrono::seconds(30));

// CPU or blocking work goes to a worker: QtConcurrent + QFutureWatcher.
#include <QtConcurrent>
auto* watcher = new QFutureWatcher<QList<Product>>(&window);
QObject::connect(watcher, &QFutureWatcher<QList<Product>>::finished, &window, [watcher] {
    const auto products = watcher->result();      // delivered back on the GUI thread
    watcher->deleteLater();
});
watcher->setFuture(QtConcurrent::run([] { return loadProductsBlocking(); }));

// QNetworkAccessManager is signal-based async HTTP:
QNetworkAccessManager nam;
QObject::connect(&nam, &QNetworkAccessManager::finished, [](QNetworkReply* reply) {
    const QByteArray body = reply->readAll();
    reply->deleteLater();
});
nam.get(QNetworkRequest(QUrl("https://api.example.com/stock")));
```

## QML: declarative UI and JavaScript bridge

```qml
// Main.qml — declarative object tree with JavaScript bindings and handlers
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

ApplicationWindow {
    width: 420; height: 320; visible: true
    title: "Shop"

    ColumnLayout {
        anchors.fill: parent
        TextField { id: filter; Layout.fillWidth: true; placeholderText: "Filter" }
        ListView {
            Layout.fillWidth: true; Layout.fillHeight: true
            model: productService.products(filter.text)   // C++ Q_INVOKABLE call; re-runs on change
            delegate: Text { text: modelData.name }       // Product is a Q_GADGET value type
        }
        Button {
            text: "Save"
            onClicked: {                                 // JavaScript signal handler
                if (productService.save(filter.text))
                    console.log("saved")
            }
        }
    }
}
```

```cpp
// The C++ side that makes the above work: Q_GADGET value type + Q_OBJECT service.
struct Product {
    Q_GADGET
    Q_PROPERTY(QString name MEMBER name)
public:
    QString name;
};

class ProductService : public QObject {
    Q_OBJECT
    Q_PROPERTY(int count READ count NOTIFY countChanged)
public:
    using QObject::QObject;
    Q_INVOKABLE QList<Product> products(const QString& filter) const;
    Q_INVOKABLE bool save(const QString& name);
    int count() const { return count_; }
signals:
    void countChanged();
private:
    int count_ = 0;
};
```

## Testing with Qt Test

```cpp
#include <QtTest>
#include <QSignalSpy>
#include "productservice.h"

class TestProductService : public QObject {
    Q_OBJECT
private slots:
    void initTestCase() { /* open test DB */ }
    void validNameEmitsCountChanged() {
        ProductService svc;
        QSignalSpy spy(&svc, &ProductService::countChanged);
        QVERIFY(svc.save("Widget"));
        QCOMPARE(spy.count(), 1);
    }
    void invalidNameIsRejected() { ProductService svc; QVERIFY(!svc.save("")); }
};
QTEST_MAIN(TestProductService)       // generates main(); QTEST_GUILESS_MAIN for non-GUI
#include "test_productservice.moc"  // AUTOMOC handles Q_OBJECT in a .cpp
// QML tests: QUICK_TEST_MAIN(ShopApp) with tst_*.qml files using TestCase/compare().
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| CMake setup | `find_package(Qt6 6.7 REQUIRED COMPONENTS Core Network Sql HttpServer)` | then `qt_standard_project_setup()` |
| Executable | `qt_add_executable(app main.cpp)` | `qt_add_qml_module` for QML files |
| Object model | `class X : public QObject { Q_OBJECT ... }` | AUTOMOC processes headers; signals/slots |
| Connect | `connect(sender, &Sender::signal, receiver, &Receiver::slot)` | type-safe pointer-to-member syntax |
| Property | `Q_PROPERTY(QString name READ name WRITE setName NOTIFY nameChanged)` | bindable from QML/C++ |
| Invokable | `Q_INVOKABLE bool save(const QString&);` | callable from QML JavaScript |
| HTTP route | `server.route("/api/v1/products/<int>", [](int id){...});` | `QHttpServer` add-on; returns `QHttpServerResponse` |
| JSON | `QJsonDocument::fromJson(bytes)` / `QJsonObject` | `QJsonDocument(obj).toJson()` |
| SQL | `q.prepare("... WHERE id = :id"); q.bindValue(":id", id); q.exec();` | `QSqlDatabase` per thread |
| Settings | `QSettings s("Org","App"); s.value("key", def);` | platform-native storage |
| Background work | `QtConcurrent::run(fn)` + `QFutureWatcher` | results delivered on GUI thread |
| Timer | `QTimer::singleShot(msecs, ctx, lambda)` | or `QTimer` + `timeout` signal |
| QML bridge | `engine.rootContext()->setContextProperty("svc", &svc)` | prefer `QML_ELEMENT`/`QML_SINGLETON` in 6.7+ |
| Test | `QTEST_MAIN(TestClass)` + `QVERIFY`/`QCOMPARE` | `QSignalSpy` verifies signals |

## Second language note: QML and JavaScript

QML is Qt's **declarative UI language**: an object tree where properties are bound to JavaScript expressions (`text: model.count`, `color: enabled ? "green" : "gray"`), signal handlers contain small JavaScript blocks (`onClicked: { ... }`), and behaviour is expressed with states, transitions, and animations instead of imperative widget mutation. The QML engine (`QQmlEngine`, backed by the QJSEngine JavaScript runtime) evaluates bindings/handlers and re-evaluates them automatically when properties change.

**Why use it.** QML targets dynamic, GPU-accelerated, touch-friendly UIs (Qt Quick scene graph) — dashboards, embedded HMIs, automotive/consumer screens, mobile-style interfaces — where animations, responsive layouts, and rapid visual iteration matter. Declarative bindings remove manual "update the widget when state changes" code, QML files can be edited and reloaded without recompiling C++ (Qt Creator live reload), and designers can own visual files. **Why keep logic in C++.** QML JavaScript is for view logic and glue; business rules, persistence, networking, and performance-critical code belong in C++ classes exposed via `Q_PROPERTY`, `Q_INVOKABLE`, and signals, because QML JS is untyped, harder to test/refactor at scale, and cannot match C++ for heavy computation. Classic desktop tools and form-heavy apps often stick with **Qt Widgets** — pure C++, native-looking, no JS engine — while Qt Quick/QML is chosen when the UI experience is the differentiator.

## Deliberately missing

- No ORM, migrations, or schema tooling; Qt Sql is query-level (`QSqlQuery`) only.
- No web MVC framework: `QHttpServer` is a slim route-to-callback server with no controllers, middleware pipeline, model binding, or templating.
- No built-in validation/auth/session/CSRF/CORS library.
- No standard package manager in the Qt installer (vcpkg/Conan are external).
- No static typing in QML/JavaScript; type information is runtime (`QVariant`, `QJSValue`), and QML errors often surface at load time.

## Pitfalls worth internalizing

- **Never block the GUI/event-loop thread.** Long DB queries, sleeps, or file scans in a slot freeze the UI and QML bindings; use `QtConcurrent`/worker `QThread` and deliver results back via signals/`QFutureWatcher`.
- **QObject thread affinity.** Objects and `QSqlDatabase` connections belong to the thread that created them; touching them from another thread without signals/queued connections is undefined behavior.
- **C++/QML ownership.** Objects exposed from C++ must outlive the QML engine or be parented to it; `setContextProperty` with a stack object that dies before `engine.exec()` leaves dangling references. Prefer `QML_ELEMENT`/`QML_SINGLETON`.
- **Bindings can be broken imperatively.** Assigning a new value to a QML property in JavaScript (`width = 100`) removes its binding; use `Qt.binding()` or keep bindings pure.
- **JavaScript in QML is untyped glue.** Keep business rules in C++; validate types at the boundary and avoid large JS modules — `qmllint`/`qmlls` help but do not replace C++ tests.
- **QML vs Widgets is a project-level choice.** Widgets suit dense desktop forms and C++-only teams; QML/Quick suits animated, touch, embedded, or brand-heavy UIs. Mixing both multiplies build size and mental model.
- **Licensing obligations.** Qt is LGPLv3/GPLv3/commercial; LGPL requires dynamic linking and relinking rights, and static linking or certain embedded devices need commercial terms. Check with legal before shipping.
- **Qt HttpServer is an add-on, not a web framework.** No middleware pipeline, limited built-in auth, no validation — fine for internal/device APIs, not a replacement for Drogon/Crow.
- **Deployment plugins.** Qt apps need platform plugins, QML modules, and the Qt Quick runtime deployed alongside the binary; `windeployqt`/`macdeployqt` exist but missing plugins show up only at runtime on the target machine.
