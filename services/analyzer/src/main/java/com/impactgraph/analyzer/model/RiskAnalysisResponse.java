package com.impactgraph.analyzer.model;

public record RiskAnalysisResponse(
    int riskScore,
    RiskSeverity severity,
    String recommendation
) {
}