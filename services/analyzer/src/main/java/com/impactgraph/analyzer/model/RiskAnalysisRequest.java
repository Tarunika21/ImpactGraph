package com.impactgraph.analyzer.model;

public record RiskAnalysisRequest(
    int breakingChanges,
    int nonBreakingChanges,
    int impactedConsumers
) {
    public RiskAnalysisRequest {
        if (breakingChanges < 0 ||
            nonBreakingChanges < 0 ||
            impactedConsumers < 0) {
            throw new IllegalArgumentException(
                "Risk analysis counts cannot be negative"
            );
        }
    }
}