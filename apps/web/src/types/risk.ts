export type RiskSeverity = 'LOW' | 'MEDIUM' | 'HIGH' | 'CRITICAL'

export type RiskAnalysis = {
  riskScore: number
  severity: RiskSeverity
  recommendation: string
}

export type RiskAssessmentFields = {
  risk?: RiskAnalysis | null
  riskStatus?: 'available' | 'unavailable'
}
