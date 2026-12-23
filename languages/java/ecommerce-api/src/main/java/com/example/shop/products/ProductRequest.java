package com.example.shop.products;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Positive;

/**
 * The create/update payload. Validation annotations on record
 * components are picked up by Spring's {@code @Valid} handling.
 */
public record ProductRequest(
        @NotBlank String name,
        String description,
        @Positive int priceCents) {}
