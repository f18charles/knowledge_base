package com.example.shop;

import com.example.shop.products.Product;
import com.example.shop.products.ProductRequest;
import com.example.shop.products.ProductStore;
import com.fasterxml.jackson.databind.ObjectMapper;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.io.TempDir;

import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;

import static org.junit.jupiter.api.Assertions.*;

/**
 * Unit test for the JSON-file catalog: no Spring, no SQLite — just
 * the store, a temp directory, and Jackson.
 */
class ProductStoreTest {

    @TempDir
    Path dir;

    private ProductStore store;

    @BeforeEach
    void setUp() throws IOException {
        store = new ProductStore(dir.resolve("products.json").toString(), new ObjectMapper());
    }

    @Test
    void createAssignsIncreasingIds() {
        Product a = store.create(new ProductRequest("Gizmo", "does things", 1999));
        Product b = store.create(new ProductRequest("Doohickey", "does other things", 999));
        assertEquals(1, a.id());
        assertEquals(2, b.id());
        assertTrue(Files.exists(dir.resolve("products.json")), "catalog file must exist after create");
    }

    @Test
    void aNewStoreContinuesIdsFromTheFile() {
        store.create(new ProductRequest("Gizmo", "", 1999));
        store.create(new ProductRequest("Doohickey", "", 999));
        ProductStore reloaded = new ProductStore(dir.resolve("products.json").toString(), new ObjectMapper());
        Product next = reloaded.create(new ProductRequest("Third", "", 500));
        assertEquals(3, next.id(), "ids must stay monotonic across restarts");
        assertEquals(2, reloaded.findAll().size());
    }

    @Test
    void updateChangesAndDeleteRemoves() {
        Product p = store.create(new ProductRequest("Gizmo", "old", 100));
        Product updated = store.update(p.id(), new ProductRequest("Gizmo", "new", 200))
                .orElseThrow();
        assertEquals(200, updated.priceCents());
        assertEquals("new", updated.description());
        assertTrue(store.delete(p.id()));
        assertEquals(0, store.findAll().size());
        assertFalse(store.delete(p.id()), "second delete must report false");
    }

    @Test
    void findByIdIsOptionalForUnknownIds() {
        assertTrue(store.findById(99).isEmpty());
        Product p = store.create(new ProductRequest("Gizmo", "", 100));
        assertTrue(store.findById(p.id()).isPresent());
    }
}
