package com.impactgraph.analyzer.service;

import com.impactgraph.analyzer.model.RiskAnalysisRequest;
import com.impactgraph.analyzer.model.RiskAnalysisResponse;
import com.impactgraph.analyzer.model.RiskSeverity;

import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.CsvSource;

import static org.junit.jupiter.api.Assertions.*;

class RiskAnalysisServiceTest {

    private final RiskAnalysisService service =
        new RiskAnalysisService();

    @ParameterizedTest
    @CsvSource({
        "0, 0, 0, 0, LOW",
        "0, 5, 0, 10, LOW",
        "0, 9, 0, 18, LOW",
        "1, 0, 0, 20, MEDIUM",
        "1, 4, 2, 48, MEDIUM",
        "2, 0, 1, 50, HIGH",
        "2, 5, 2, 70, HIGH",
        "3, 4, 1, 78, HIGH",
        "4, 0, 0, 80, CRITICAL",
        "5, 0, 0, 100, CRITICAL",
        "10, 10, 10, 100, CRITICAL"
    })
    void shouldCalculateRiskScoreAndSeverity(
        int breakingChanges,
        int nonBreakingChanges,
        int impactedConsumers,
        int expectedScore,
        RiskSeverity expectedSeverity
    ) {
        RiskAnalysisRequest request =
            new RiskAnalysisRequest(
                breakingChanges,
                nonBreakingChanges,
                impactedConsumers
            );

        RiskAnalysisResponse response =
            service.analyze(request);

        assertEquals(
            expectedScore,
            response.riskScore()
        );

        assertEquals(
            expectedSeverity,
            response.severity()
        );
    }

    @ParameterizedTest
    @CsvSource({
        "0, 0, 0, Safe to release",
        "1, 0, 0, Review before release",
        "2, 0, 1, Consumer coordination required",
        "4, 0, 0, Block release pending resolution"
    })
    void shouldReturnCorrectRecommendation(
        int breakingChanges,
        int nonBreakingChanges,
        int impactedConsumers,
        String expectedRecommendation
    ) {
        RiskAnalysisRequest request =
            new RiskAnalysisRequest(
                breakingChanges,
                nonBreakingChanges,
                impactedConsumers
            );

        RiskAnalysisResponse response =
            service.analyze(request);

        assertEquals(
            expectedRecommendation,
            response.recommendation()
        );
    }

    @ParameterizedTest
    @CsvSource({
        "-1, 0, 0",
        "0, -1, 0",
        "0, 0, -1",
        "-1, -1, -1"
    })
    void shouldRejectNegativeCounts(
        int breakingChanges,
        int nonBreakingChanges,
        int impactedConsumers
    ) {
        IllegalArgumentException exception =
            assertThrows(
                IllegalArgumentException.class,
                () -> new RiskAnalysisRequest(
                    breakingChanges,
                    nonBreakingChanges,
                    impactedConsumers
                )
            );

        assertEquals(
            "Risk analysis counts cannot be negative",
            exception.getMessage()
        );
    }

    @Test
    void shouldPreventIntegerOverflow() {
        RiskAnalysisRequest request =
            new RiskAnalysisRequest(
                Integer.MAX_VALUE,
                Integer.MAX_VALUE,
                Integer.MAX_VALUE
            );

        RiskAnalysisResponse response =
            service.analyze(request);

        assertEquals(100, response.riskScore());

        assertEquals(
            RiskSeverity.CRITICAL,
            response.severity()
        );
    }
}