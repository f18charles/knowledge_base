package com.example.shop.products;

import com.fasterxml.jackson.databind.ObjectMapper;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.stereotype.Service;

import java.io.IOException;
import java.io.UncheckedIOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.StandardCopyOption;
import java.util.ArrayList;
import java.util.List;
import java.util.Optional;

/**
 * The product catalog, persisted as a single JSON file.
 *
 * Two persistence technologies in one API is deliberate: the catalog
 * is a static-ish dataset (a file is the honest storage for it), while
 * orders are transactional (SQLite is). See OrderRepository.
 *
 * Concurrency model: every mutation is {@code synchronized} — Java's
 * intrinsic lock, the opposite of Go's "don't share state" channel
 * model. For a file-backed catalog the lock is the simplest correct
 * answer; there is no runtime scheduler to help.
 */
@Service
public class ProductStore {

    private final Path file;
    private final ObjectMapper mapper;
    private final List<Product> products = new ArrayList<>();
    private long nextId = 1;

    public ProductStore(@Value("${app.products-file:./data/products.json}") String file,
                        ObjectMapper mapper) throws IOException {
        this.file = Path.of(file);
        this.mapper = mapper;
        load();
    }

    public synchronized List<Product> findAll() {
        return List.copyOf(products); // defensive copy: callers cannot mutate the store
    }

    public synchronized Optional<Product> findById(long id) {
        return products.stream().filter(p -> p.id() == id).findFirst();
    }

    public synchronized Product create(ProductRequest request) {
        Product p = new Product(nextId++, request.name().trim(), request.description(), request.priceCents());
        products.add(p);
        save();
        return p;
    }

    public synchronized Optional<Product> update(long id, ProductRequest request) {
        int at = indexOf(id);
        if (at < 0) {
            return Optional.empty();
        }
        Product updated = new Product(id, request.name().trim(), request.description(), request.priceCents());
        products.set(at, updated);
        save();
        return Optional.of(updated);
    }

    public synchronized boolean delete(long id) {
        int at = indexOf(id);
        if (at < 0) {
            return false;
        }
        products.remove(at);
        save();
        return true;
    }

    private int indexOf(long id) {
        for (int i = 0; i < products.size(); i++) {
            if (products.get(i).id() == id) {
                return i;
            }
        }
        return -1;
    }

    private void load() throws IOException {
        if (!Files.exists(file)) {
            return;
        }
        try (var reader = Files.newBufferedReader(file)) { // try-with-resources
            Product[] existing = mapper.readValue(reader, Product[].class);
            products.clear();
            for (Product p : existing) {
                products.add(p);
                nextId = Math.max(nextId, p.id() + 1); // ids stay monotonic across restarts
            }
        }
    }

    private void save() {
        try {
            Path parent = file.toAbsolutePath().getParent();
            if (parent != null) {
                Files.createDirectories(parent);
            }
            // Atomic write: dump to a temp file in the same directory,
            // then rename over the target. A crash can never leave a
            // half-written catalog — the same trick as the Go app.
            Path tmp = Files.createTempFile(parent, "products-", ".tmp");
            try {
                mapper.writerWithDefaultPrettyPrinter().writeValue(tmp.toFile(), products);
                Files.move(tmp, file, StandardCopyOption.REPLACE_EXISTING);
            } finally {
                Files.deleteIfExists(tmp);
            }
        } catch (IOException e) {
            throw new UncheckedIOException("Failed to save the product catalog", e);
        }
    }
}
