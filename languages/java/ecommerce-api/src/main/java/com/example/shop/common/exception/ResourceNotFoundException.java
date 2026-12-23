package com.example.shop.common.exception;

/**
 * Thrown when a lookup misses; mapped to 404 by the
 * {@link GlobalExceptionHandler}.
 */
public class ResourceNotFoundException extends RuntimeException {

    public ResourceNotFoundException(String message) {
        super(message);
    }
}
