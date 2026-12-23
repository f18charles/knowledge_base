package com.example.shop.orders;

/**
 * The order state machine, expressed as a switch expression over the
 * enum — the compiler forces every status to be considered.
 *
 * PENDING -> SHIPPED | CANCELLED
 * SHIPPED -> DELIVERED
 * DELIVERED / CANCELLED are terminal.
 */
public enum OrderStatus {

    PENDING, SHIPPED, DELIVERED, CANCELLED;

    public boolean canTransitionTo(OrderStatus next) {
        return switch (this) {
            case PENDING -> next == SHIPPED || next == CANCELLED;
            case SHIPPED -> next == DELIVERED;
            default -> false;
        };
    }
}
