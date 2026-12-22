package com.impactgraph.analyzer.controller;

import org.junit.jupiter.api.Test;

import java.time.Instant;
import java.util.Map;

import static org.junit.jupiter.api.Assertions.*;

class HealthControllerTest {

    private final HealthController controller =
            new HealthController();

    @Test
    void shouldReturnHealthyStatus() {
        Map<String, Object> response = controller.health();

        assertEquals("healthy", response.get("status"));
    }

    @Test
    void shouldReturnCorrectServiceName() {
        Map<String, Object> response = controller.health();

        assertEquals(
            "impactgraph-analyzer",
            response.get("service")
        );
    }

    @Test
    void shouldReturnValidTimestamp() {
        Map<String, Object> response = controller.health();

        assertNotNull(response.get("timestamp"));

        assertDoesNotThrow(() ->
            Instant.parse(response.get("timestamp").toString())
        );
    }
}