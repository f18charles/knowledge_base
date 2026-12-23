package com.example.shop.orders;

import java.time.Instant;
import java.util.List;

public record Order(long id, OrderStatus status, int totalCents, List<OrderItem> items, Instant createdAt) {}
