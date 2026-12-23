package com.example.shop.orders;

import jakarta.validation.Valid;
import org.springframework.http.HttpStatus;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PatchMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.ResponseStatus;
import org.springframework.web.bind.annotation.RestController;

import java.util.List;

@RestController
@RequestMapping("/api/v1/orders")
public class OrderController {

    private final OrderService service;

    public OrderController(OrderService service) {
        this.service = service;
    }

    @PostMapping
    @ResponseStatus(HttpStatus.CREATED)
    public OrderResponse create(@Valid @RequestBody OrderRequest request) {
        return service.create(request);
    }

    @GetMapping
    public List<OrderResponse> list() {
        return service.findAll();
    }

    @GetMapping("/{id}")
    public OrderResponse get(@PathVariable long id) {
        return service.findById(id);
    }

    @GetMapping("/status/{status}")
    public List<OrderResponse> byStatus(@PathVariable OrderStatus status) {
        return service.findByStatus(status);
    }

    @PatchMapping("/{id}/status")
    public OrderResponse setStatus(@PathVariable long id, @Valid @RequestBody StatusRequest request) {
        return service.setStatus(id, request.status());
    }

    /** PATCH /{id}/status takes exactly one field. */
    public record StatusRequest(OrderStatus status) {}
}
