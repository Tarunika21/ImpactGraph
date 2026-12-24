package com.impactgraph.analyzer.controller;

import com.impactgraph.analyzer.exception.GlobalExceptionHandler;
import com.impactgraph.analyzer.service.RiskAnalysisService;

import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;

import org.springframework.http.MediaType;
import org.springframework.test.web.servlet.MockMvc;
import org.springframework.test.web.servlet.setup.MockMvcBuilders;

import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.*;

class RiskAnalysisControllerTest {

    private MockMvc mockMvc;

    private static final String ENDPOINT =
            "/api/v1/risk/analyze";

    @BeforeEach
    void setUp() {
        RiskAnalysisService service =
                new RiskAnalysisService();

        RiskAnalysisController controller =
                new RiskAnalysisController(service);

        mockMvc = MockMvcBuilders
                .standaloneSetup(controller)
                .setControllerAdvice(
                        new GlobalExceptionHandler()
                )
                .build();
    }

    @Test
    void shouldReturnZeroRiskWhenNoChanges() throws Exception {

        mockMvc.perform(post(ENDPOINT)
                .contentType(MediaType.APPLICATION_JSON)
                .content("""
                        {
                            "breakingChanges": 0,
                            "nonBreakingChanges": 0,
                            "impactedConsumers": 0
                        }
                        """))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.riskScore").value(0))
                .andExpect(jsonPath("$.severity").value("LOW"))
                .andExpect(jsonPath("$.recommendation")
                        .value("Safe to release"));
    }

    @Test
    void shouldReturnLowRiskForNonBreakingChanges()
            throws Exception {

        mockMvc.perform(post(ENDPOINT)
                .contentType(MediaType.APPLICATION_JSON)
                .content("""
                        {
                            "breakingChanges": 0,
                            "nonBreakingChanges": 5,
                            "impactedConsumers": 0
                        }
                        """))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.riskScore").value(10))
                .andExpect(jsonPath("$.severity").value("LOW"));
    }

    @Test
    void shouldReturnHighRiskForImpactedConsumers()
            throws Exception {

        mockMvc.perform(post(ENDPOINT)
                .contentType(MediaType.APPLICATION_JSON)
                .content("""
                        {
                            "breakingChanges": 2,
                            "nonBreakingChanges": 3,
                            "impactedConsumers": 2
                        }
                        """))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.riskScore").value(66))
                .andExpect(jsonPath("$.severity").value("HIGH"))
                .andExpect(jsonPath("$.recommendation")
                        .value("Consumer coordination required"));
    }

    @Test
    void shouldCapCriticalRiskScoreAtOneHundred()
            throws Exception {

        mockMvc.perform(post(ENDPOINT)
                .contentType(MediaType.APPLICATION_JSON)
                .content("""
                        {
                            "breakingChanges": 10,
                            "nonBreakingChanges": 5,
                            "impactedConsumers": 8
                        }
                        """))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.riskScore").value(100))
                .andExpect(jsonPath("$.severity").value("CRITICAL"))
                .andExpect(jsonPath("$.recommendation")
                        .value("Block release pending resolution"));
    }

    @Test
    void shouldRejectNegativeCounts() throws Exception {

        mockMvc.perform(post(ENDPOINT)
                .contentType(MediaType.APPLICATION_JSON)
                .content("""
                        {
                            "breakingChanges": -1,
                            "nonBreakingChanges": 0,
                            "impactedConsumers": 0
                        }
                        """))
                .andExpect(status().isBadRequest())
                .andExpect(jsonPath("$.status").value(400))
                .andExpect(jsonPath("$.error").value("Bad Request"))
                .andExpect(jsonPath("$.message")
                        .value("Risk analysis counts cannot be negative"))
                .andExpect(jsonPath("$.path").value(ENDPOINT))
                .andExpect(jsonPath("$.timestamp").exists());
    }

    @Test
    void shouldRejectMalformedJson() throws Exception {

        mockMvc.perform(post(ENDPOINT)
                .contentType(MediaType.APPLICATION_JSON)
                .content("{invalid-json}"))
                .andExpect(status().isBadRequest())
                .andExpect(jsonPath("$.status").value(400))
                .andExpect(jsonPath("$.message")
                        .value("Invalid or malformed request body"))
                .andExpect(jsonPath("$.path").value(ENDPOINT));
    }

    @Test
    void shouldRejectMissingRequestBody() throws Exception {

        mockMvc.perform(post(ENDPOINT)
                .contentType(MediaType.APPLICATION_JSON))
                .andExpect(status().isBadRequest())
                .andExpect(jsonPath("$.status").value(400))
                .andExpect(jsonPath("$.message")
                        .value("Invalid or malformed request body"));
    }
}