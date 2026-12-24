package com.impactgraph.analyzer.service;

import com.impactgraph.analyzer.model.RiskAnalysisRequest;
import com.impactgraph.analyzer.model.RiskAnalysisResponse;
import com.impactgraph.analyzer.model.RiskSeverity;

import org.springframework.stereotype.Service;

@Service
public class RiskAnalysisService {

    private static final int BREAKING_CHANGE_WEIGHT = 20;
    private static final int NON_BREAKING_CHANGE_WEIGHT = 2;
    private static final int IMPACTED_CONSUMER_WEIGHT = 10;
    private static final int MAX_RISK_SCORE = 100;

    public RiskAnalysisResponse analyze(
        RiskAnalysisRequest request
    ) {
        long rawScore =
            (long) request.breakingChanges()
                * BREAKING_CHANGE_WEIGHT
            + (long) request.nonBreakingChanges()
                * NON_BREAKING_CHANGE_WEIGHT
            + (long) request.impactedConsumers()
                * IMPACTED_CONSUMER_WEIGHT;

        int riskScore = (int) Math.min(
            rawScore,
            MAX_RISK_SCORE
        );

        RiskSeverity severity = classifySeverity(riskScore);

        String recommendation = getRecommendation(severity);

        return new RiskAnalysisResponse(
            riskScore,
            severity,
            recommendation
        );
    }

    private RiskSeverity classifySeverity(int score) {
        if (score >= 80) {
            return RiskSeverity.CRITICAL;
        }

        if (score >= 50) {
            return RiskSeverity.HIGH;
        }

        if (score >= 20) {
            return RiskSeverity.MEDIUM;
        }

        return RiskSeverity.LOW;
    }

    private String getRecommendation(RiskSeverity severity) {
        return switch (severity) {
            case LOW -> "Safe to release";
            case MEDIUM -> "Review before release";
            case HIGH -> "Consumer coordination required";
            case CRITICAL -> "Block release pending resolution";
        };
    }
}