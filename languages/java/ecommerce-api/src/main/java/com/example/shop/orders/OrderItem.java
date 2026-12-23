package com.example.shop.orders;

/**
 * An order line. {@code priceCents} is a snapshot taken at purchase:
 * the catalog may change later, but an order is a contract — the
 * price the buyer actually paid never moves.
 */
public record OrderItem(long productId, int quantity, int priceCents) {

    public int lineTotalCents() {
        return priceCents * quantity;
    }
}
