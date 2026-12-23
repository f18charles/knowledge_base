package com.example.shop.common;

import java.time.Instant;

/**
 * The single error shape every failure leaves the API in. Borrowed from
 * lets-play: no error-code inventing, just HTTP status + a message.
 */
public record ErrorResponse(Instant timestamp, int status, String error, String message, String path) {}
