package com.example.shop;

import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;

@SpringBootApplication
public class ShopApplication {

    // Best-effort: make sure the data directory exists before the SQLite
    // driver or the JSON product store touch it. Both stores also create
    // their own parent directories on first write, so this is a safety
    // net, not the only guarantee.
    static {
        try {
            Files.createDirectories(Path.of("data"));
        } catch (IOException ignored) {
        }
    }

    public static void main(String[] args) {
        SpringApplication.run(ShopApplication.class, args);
    }
}
