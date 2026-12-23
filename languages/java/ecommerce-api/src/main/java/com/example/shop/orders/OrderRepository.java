package com.example.shop.orders;

import com.fasterxml.jackson.core.type.TypeReference;
import com.fasterxml.jackson.databind.ObjectMapper;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.jdbc.core.RowMapper;
import org.springframework.jdbc.support.GeneratedKeyHolder;
import org.springframework.jdbc.support.KeyHolder;
import org.springframework.stereotype.Repository;

import java.sql.PreparedStatement;
import java.sql.Statement;
import java.sql.Timestamp;
import java.util.List;
import java.util.Optional;

/**
 * Orders in SQLite, through plain JdbcTemplate — no ORM magic: one
 * prepared statement, one row mapper, nothing hidden.
 *
 * The items column is a JSON array serialized with the same Jackson
 * mapper the web layer uses; SQLite stores it as TEXT. This is the
 * "json inside sqlite" corner of the persistence rule: the relational
 * table is the source of truth, the JSON column is a payload.
 */
@Repository
public class OrderRepository {

    private final JdbcTemplate jdbc;
    private final ObjectMapper mapper;
    private final TypeReference<List<OrderItem>> itemType = new TypeReference<>() {};

    public OrderRepository(JdbcTemplate jdbc, ObjectMapper mapper) {
        this.jdbc = jdbc;
        this.mapper = mapper;
    }

    public Order save(Order order) {
        KeyHolder keys = new GeneratedKeyHolder();
        jdbc.update(con -> {
            PreparedStatement ps = con.prepareStatement(
                    "INSERT INTO orders (status, total_cents, items, created_at) VALUES (?, ?, ?, ?)",
                    Statement.RETURN_GENERATED_KEYS);
            ps.setString(1, order.status().name());
            ps.setInt(2, order.totalCents());
            ps.setString(3, writeItems(order.items()));
            ps.setTimestamp(4, Timestamp.from(order.createdAt()));
            return ps;
        }, keys);
        Number id = keys.getKey();
        if (id == null) {
            throw new IllegalStateException("SQLite did not return the generated order id");
        }
        return new Order(id.longValue(), order.status(), order.totalCents(), order.items(), order.createdAt());
    }

    public Optional<Order> findById(long id) {
        List<Order> rows = jdbc.query("SELECT * FROM orders WHERE id = ?", rowMapper(), id);
        return rows.isEmpty() ? Optional.empty() : Optional.of(rows.get(0));
    }

    public List<Order> findAll() {
        return jdbc.query("SELECT * FROM orders ORDER BY id", rowMapper());
    }

    public List<Order> findByStatus(OrderStatus status) {
        return jdbc.query("SELECT * FROM orders WHERE status = ? ORDER BY id", rowMapper(), status.name());
    }

    public int updateStatus(long id, OrderStatus status) {
        return jdbc.update("UPDATE orders SET status = ? WHERE id = ?", status.name(), id);
    }

    private RowMapper<Order> rowMapper() {
        return (rs, rowNum) -> new Order(
                rs.getLong("id"),
                OrderStatus.valueOf(rs.getString("status")),
                rs.getInt("total_cents"),
                readItems(rs.getString("items")),
                rs.getTimestamp("created_at").toInstant());
    }

    private String writeItems(List<OrderItem> items) {
        try {
            return mapper.writeValueAsString(items);
        } catch (Exception e) {
            throw new IllegalStateException("Failed to serialize order items", e);
        }
    }

    private List<OrderItem> readItems(String json) {
        try {
            return List.copyOf(mapper.readValue(json, itemType));
        } catch (Exception e) {
            throw new IllegalStateException("Failed to deserialize order items", e);
        }
    }
}
