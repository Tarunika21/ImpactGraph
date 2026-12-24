package com.impactgraph.analyzer.controller;

import com.impactgraph.analyzer.model.RiskAnalysisRequest;
import com.impactgraph.analyzer.model.RiskAnalysisResponse;
import com.impactgraph.analyzer.service.RiskAnalysisService;

import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
@RequestMapping("/api/v1/risk")
public class RiskAnalysisController {

    private final RiskAnalysisService riskAnalysisService;

    public RiskAnalysisController(
        RiskAnalysisService riskAnalysisService
    ) {
        this.riskAnalysisService = riskAnalysisService;
    }

    @PostMapping("/analyze")
    public ResponseEntity<RiskAnalysisResponse> analyze(
        @RequestBody RiskAnalysisRequest request
    ) {
        RiskAnalysisResponse response =
            riskAnalysisService.analyze(request);

        return ResponseEntity.ok(response);
    }
}