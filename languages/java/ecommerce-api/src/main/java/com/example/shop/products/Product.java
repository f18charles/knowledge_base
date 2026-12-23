package com.example.shop.products;

/**
 * A catalog item, persisted as one row of the JSON catalog file.
 *
 * Records = value types: constructor + accessors + value-based
 * equals/hashCode/toString, all generated. Note the accessors are
 * {@code priceCents()}, not {@code getPriceCents()} — records do not
 * follow the bean convention.
 *
 * Money is integer cents on purpose: no float ever touches a price.
 */
public record Product(long id, String name, String description, int priceCents) {}
