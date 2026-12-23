package com.example.shop.orders;

import java.time.Instant;
import java.util.List;

/**
 * The read model returned to clients. {@code from()} is the static
 * factory the lets-play DTOs use — one place that knows how to turn
 * a domain object into its wire shape.
 */
public record OrderResponse(long id, OrderStatus status, int totalCents, List<OrderItem> items, Instant createdAt) {

    public static OrderResponse from(Order order) {
        return new OrderResponse(order.id(), order.status(), order.totalCents(),
                List.copyOf(order.items()), order.createdAt());
    }
}
