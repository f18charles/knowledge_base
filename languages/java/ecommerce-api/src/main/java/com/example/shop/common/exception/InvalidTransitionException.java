package com.example.shop.common.exception;

/**
 * Thrown when an order status transition is not allowed by the state
 * machine; mapped to 409 Conflict.
 */
public class InvalidTransitionException extends RuntimeException {

    public InvalidTransitionException(String message) {
        super(message);
    }
}
