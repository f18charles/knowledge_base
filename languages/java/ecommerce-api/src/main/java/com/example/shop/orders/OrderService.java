package com.example.shop.orders;

import com.example.shop.common.exception.InvalidTransitionException;
import com.example.shop.common.exception.ResourceNotFoundException;
import com.example.shop.products.Product;
import com.example.shop.products.ProductStore;
import org.springframework.stereotype.Service;

import java.time.Instant;
import java.util.List;

/**
 * The order workflow: price lookup, total, persistence, and the
 * status state machine. The only place that knows both stores.
 */
@Service
public class OrderService {

    private final OrderRepository orders;
    private final ProductStore products;

    public OrderService(OrderRepository orders, ProductStore products) {
        this.orders = orders;
        this.products = products;
    }

    public OrderResponse create(OrderRequest request) {
        // Streams: resolve every line against the catalog, snapshot
        // the price, and sum — one pass, no temp lists.
        List<OrderItem> items = request.items().stream()
                .map(item -> {
                    Product p = products.findById(item.productId())
                            .orElseThrow(() -> new ResourceNotFoundException(
                                    "Product not found: " + item.productId()));
                    return new OrderItem(p.id(), item.quantity(), p.priceCents());
                })
                .toList();
        int total = items.stream().mapToInt(OrderItem::lineTotalCents).sum();

        Order saved = orders.save(new Order(0, OrderStatus.PENDING, total, items, Instant.now()));
        return OrderResponse.from(saved);
    }

    public OrderResponse findById(long id) {
        return OrderResponse.from(getOrThrow(id));
    }

    public List<OrderResponse> findAll() {
        return orders.findAll().stream().map(OrderResponse::from).toList();
    }

    public List<OrderResponse> findByStatus(OrderStatus status) {
        return orders.findByStatus(status).stream().map(OrderResponse::from).toList();
    }

    public OrderResponse setStatus(long id, OrderStatus target) {
        Order current = getOrThrow(id);
        if (!current.status().canTransitionTo(target)) {
            throw new InvalidTransitionException(
                    "Cannot move order " + id + " from " + current.status() + " to " + target);
        }
        orders.updateStatus(id, target);
        return OrderResponse.from(getOrThrow(id));
    }

    private Order getOrThrow(long id) {
        return orders.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Order not found: " + id));
    }
}
