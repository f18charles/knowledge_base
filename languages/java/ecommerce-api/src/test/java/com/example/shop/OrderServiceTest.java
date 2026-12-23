package com.example.shop;

import com.example.shop.common.exception.InvalidTransitionException;
import com.example.shop.common.exception.ResourceNotFoundException;
import com.example.shop.orders.Order;
import com.example.shop.orders.OrderItem;
import com.example.shop.orders.OrderRequest;
import com.example.shop.orders.OrderRepository;
import com.example.shop.orders.OrderResponse;
import com.example.shop.orders.OrderService;
import com.example.shop.orders.OrderStatus;
import com.example.shop.products.Product;
import com.example.shop.products.ProductRequest;
import com.example.shop.products.ProductStore;
import com.fasterxml.jackson.databind.ObjectMapper;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.io.TempDir;

import java.io.IOException;
import java.nio.file.Path;
import java.time.Instant;
import java.util.List;
import java.util.Optional;

import static org.junit.jupiter.api.Assertions.*;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.when;

/**
 * Service-layer test: a real ProductStore (temp file) plus a mocked
 * OrderRepository — the seam between the two persistence technologies
 * is exactly where the business rules live.
 */
class OrderServiceTest {

    @TempDir
    Path dir;

    private ProductStore products;
    private OrderRepository orders;
    private OrderService service;

    @BeforeEach
    void setUp() throws IOException {
        products = new ProductStore(dir.resolve("products.json").toString(), new ObjectMapper());
        orders = mock(OrderRepository.class);
        service = new OrderService(orders, products);
    }

    /** Make save() behave like SQLite: hand back the order with a real id. */
    private void saveLikeSqlite() {
        when(orders.save(any(Order.class))).thenAnswer(inv -> {
            Order o = inv.getArgument(0);
            return new Order(1, o.status(), o.totalCents(), o.items(), o.createdAt());
        });
    }

    @Test
    void createComputesTotalAndSnapshotsPrices() {
        saveLikeSqlite();
        Product p = products.create(new ProductRequest("Gizmo", "", 1999));
        OrderResponse r = service.create(new OrderRequest(List.of(new OrderRequest.Item(p.id(), 3))));
        assertEquals(5997, r.totalCents());
        assertEquals(1999, r.items().get(0).priceCents(), "the catalog price at purchase time must be kept");
        assertEquals(OrderStatus.PENDING, r.status());
    }

    @Test
    void createWithUnknownProductThrowsNotFound() {
        saveLikeSqlite();
        assertThrows(ResourceNotFoundException.class,
                () -> service.create(new OrderRequest(List.of(new OrderRequest.Item(99, 1)))));
    }

    @Test
    void statusTransitionsAreEnforced() {
        Product p = products.create(new ProductRequest("Gizmo", "", 100));
        OrderItem item = new OrderItem(p.id(), 1, p.priceCents());
        // A stateful mock: updateStatus() actually moves the state, so
        // the second setStatus sees the order as it now is.
        OrderStatus[] state = {OrderStatus.PENDING};
        when(orders.findById(5L)).thenAnswer(inv ->
                Optional.of(new Order(5, state[0], p.priceCents(), List.of(item), Instant.now())));
        when(orders.updateStatus(5L, any(OrderStatus.class))).thenAnswer(inv -> {
            state[0] = inv.getArgument(1);
            return 1;
        });

        service.setStatus(5, OrderStatus.SHIPPED); // PENDING -> SHIPPED is legal
        assertThrows(InvalidTransitionException.class,
                () -> service.setStatus(5, OrderStatus.CANCELLED),
                "SHIPPED -> CANCELLED must be rejected by the state machine");
    }

    @Test
    void setStatusOnMissingOrderThrowsNotFound() {
        when(orders.findById(42L)).thenReturn(Optional.empty());
        assertThrows(ResourceNotFoundException.class, () -> service.setStatus(42, OrderStatus.SHIPPED));
    }
}
