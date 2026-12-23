package com.example.shop.products;

import com.example.shop.common.exception.ResourceNotFoundException;
import org.springframework.stereotype.Service;

import java.util.List;
import java.util.Optional;

/**
 * Business rules for products. The controller stays thin; the store
 * stays dumb; the service decides.
 */
@Service
public class ProductService {

    private final ProductStore store;

    public ProductService(ProductStore store) {
        this.store = store;
    }

    public List<Product> findAll() {
        return store.findAll();
    }

    public Product findById(long id) {
        return store.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Product not found: " + id));
    }

    public Product create(ProductRequest request) {
        return store.create(request);
    }

    public Product update(long id, ProductRequest request) {
        findById(id); // 404 up front if the id does not exist
        return store.update(id, request)
                .orElseThrow(() -> new ResourceNotFoundException("Product not found: " + id));
    }

    public void delete(long id) {
        if (!store.delete(id)) {
            throw new ResourceNotFoundException("Product not found: " + id);
        }
    }
}
