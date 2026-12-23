package com.example.shop;

import org.junit.jupiter.api.BeforeAll;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.boot.test.context.SpringBootTest;

import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

import static org.junit.jupiter.api.Assertions.*;

/**
 * Full-stack test: real Spring context, real SQLite file, real JSON
 * catalog file, real HTTP on a random port — no mocks, no slices.
 *
 * Style borrowed from lets-play's ApiIntegrationTest.
 */
@SpringBootTest(
    webEnvironment = SpringBootTest.WebEnvironment.RANDOM_PORT,
    properties = {
        "spring.datasource.url=jdbc:sqlite:data/test-shop.db",
        "app.products-file=data/test-products.json"
    })
class ApiIntegrationTest {

    record Resp(int status, String body) {}

    @BeforeAll
    static void cleanStorage() {
        // The context (and with it the catalog load) happens after this,
        // so deleting before the first test gives every run a blank slate.
        deleteQuietly("data/test-products.json");
        deleteQuietly("data/test-shop.db");
    }

    private static void deleteQuietly(String p) {
        try {
            Files.deleteIfExists(Path.of(p));
        } catch (Exception ignored) {
        }
    }

    @Value("${local.server.port}")
    int port;

    private final HttpClient http = HttpClient.newHttpClient();

    // ---------- helpers ----------

    private Resp call(String method, String path, String json) throws Exception {
        HttpRequest.Builder b = HttpRequest.newBuilder(URI.create("http://localhost:" + port + path))
            .header("Content-Type", "application/json")
            .method(method, json == null
                ? HttpRequest.BodyPublishers.noBody()
                : HttpRequest.BodyPublishers.ofString(json));
        HttpResponse<String> res = http.send(b.build(), HttpResponse.BodyHandlers.ofString());
        return new Resp(res.statusCode(), res.body());
    }

    private static long fieldLong(String json, String name) {
        Matcher m = Pattern.compile("\"" + name + "\"\\s*:\\s*(-?\\d+)").matcher(json);
        assertTrue(m.find(), "field '" + name + "' not found in: " + json);
        return Long.parseLong(m.group(1));
    }

    private long createProduct(String name, int priceCents) throws Exception {
        Resp r = call("POST", "/api/v1/products",
            "{\"name\":\"" + name + "\",\"description\":\"test item\",\"priceCents\":" + priceCents + "}");
        assertEquals(201, r.status(), r.body());
        return fieldLong(r.body(), "id");
    }

    // ---------- products (JSON catalog) ----------

    @Test
    void productCrudRoundTrip() throws Exception {
        long id = createProduct("Gizmo", 1999);
        Resp got = call("GET", "/api/v1/products/" + id, null);
        assertEquals(200, got.status(), got.body());
        assertTrue(got.body().contains("\"name\":\"Gizmo\""), got.body());

        Resp updated = call("PUT", "/api/v1/products/" + id,
            "{\"name\":\"Gizmo 2\",\"description\":\"x\",\"priceCents\":2499}");
        assertEquals(200, updated.status(), updated.body());
        assertEquals(2499, fieldLong(updated.body(), "priceCents"));

        assertEquals(204, call("DELETE", "/api/v1/products/" + id, null).status());
        assertEquals(404, call("GET", "/api/v1/products/" + id, null).status());
    }

    @Test
    void unknownProductIs404WithEnvelope() {
        Resp r = call("GET", "/api/v1/products/9999", null);
        assertEquals(404, r.status(), r.body());
        assertTrue(r.body().contains("\"status\":404"), r.body());
        assertTrue(r.body().contains("\"path\""), r.body());
    }

    @Test
    void validationRejectsBadProduct() {
        Resp r = call("POST", "/api/v1/products", "{\"name\":\"\",\"priceCents\":-5}");
        assertEquals(400, r.status(), r.body());
        assertTrue(r.body().contains("name") && r.body().contains("priceCents"), r.body());
    }

    // ---------- orders (SQLite) ----------

    @Test
    void fullOrderFlow() throws Exception {
        long productId = createProduct("Gizmo", 1999);
        Resp order = call("POST", "/api/v1/orders",
            "{\"items\":[{\"productId\":" + productId + ",\"quantity\":3}]}");
        assertEquals(201, order.status(), order.body());
        assertEquals(5997, fieldLong(order.body(), "totalCents"));
        long orderId = fieldLong(order.body(), "id");

        assertEquals(200, call("PATCH", "/api/v1/orders/" + orderId + "/status",
            "{\"status\":\"SHIPPED\"}").status());
        Resp conflict = call("PATCH", "/api/v1/orders/" + orderId + "/status",
            "{\"status\":\"CANCELLED\"}");
        assertEquals(409, conflict.status(), conflict.body());
        assertTrue(conflict.body().contains("Cannot move order"), conflict.body());
    }

    @Test
    void orderForUnknownProductIs404() {
        Resp r = call("POST", "/api/v1/orders", "{\"items\":[{\"productId\":9999,\"quantity\":1}]}");
        assertEquals(404, r.status(), r.body());
        assertTrue(r.body().contains("Product not found"), r.body());
    }

    @Test
    void unknownOrderIs404() {
        assertEquals(404, call("GET", "/api/v1/orders/424242", null).status());
    }

    @Test
    void listOrdersByStatus() throws Exception {
        long productId = createProduct("Doohickey", 500);
        long orderId = fieldLong(call("POST", "/api/v1/orders",
            "{\"items\":[{\"productId\":" + productId + ",\"quantity\":1}]}").body(), "id");
        call("PATCH", "/api/v1/orders/" + orderId + "/status", "{\"status\":\"SHIPPED\"}");
        Resp shipped = call("GET", "/api/v1/orders/status/SHIPPED", null);
        assertEquals(200, shipped.status(), shipped.body());
        assertTrue(shipped.body().contains("\"id\":" + orderId), shipped.body());
    }

    @Test
    void emptyOrderIsRejected() {
        assertEquals(400, call("POST", "/api/v1/orders", "{\"items\":[]}").status());
    }
}
