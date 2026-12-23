package com.example.shop.orders;

import jakarta.validation.constraints.NotEmpty;
import jakarta.validation.constraints.Positive;

/**
 * The order payload: a non-empty list of items. The nested record
 * keeps the "Request" shape in one place; the service resolves each
 * productId against the catalog.
 */
public record OrderRequest(@NotEmpty List<Item> items) {

    public record Item(@Positive long productId, @Positive int quantity) {}
}
