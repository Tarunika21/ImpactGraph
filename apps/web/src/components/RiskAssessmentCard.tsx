import type { RiskAnalysis, RiskAssessmentFields } from '../types/risk'
import './RiskAssessmentCard.css'

type RiskAssessmentCardProps = {
  assessment: RiskAssessmentFields | null | undefined
}

function isValidRisk(risk: RiskAnalysis | null | undefined): risk is RiskAnalysis {
  return Boolean(
    risk &&
      Number.isInteger(risk.riskScore) &&
      risk.riskScore >= 0 &&
      risk.riskScore <= 100 &&
      ['LOW', 'MEDIUM', 'HIGH', 'CRITICAL'].includes(risk.severity) &&
      typeof risk.recommendation === 'string' &&
      risk.recommendation.trim(),
  )
}

function RiskAssessmentCard({ assessment }: RiskAssessmentCardProps) {
  const risk = assessment?.risk
  const riskStatus = assessment?.riskStatus
  const isLegacy = riskStatus === undefined && risk == null

  if (riskStatus === 'unavailable' || !isValidRisk(risk)) {
    return (
      <section className="risk-card" aria-label="Release risk assessment">
        <div className="risk-card-header">
          <h3 className="risk-card-title">Release Risk Assessment</h3>
          <span className="risk-badge risk-neutral">
            {isLegacy ? 'Not recorded' : 'Unavailable'}
          </span>
        </div>
        <p className="risk-message">
          {isLegacy
            ? 'Risk analysis was not recorded for this report.'
            : 'Risk analysis is unavailable. The comparison and consumer impact results are still available.'}
        </p>
      </section>
    )
  }

  const severityClass = `risk-${risk.severity.toLowerCase()}`

  return (
    <section className="risk-card" aria-label="Release risk assessment">
      <div className="risk-card-header">
        <h3 className="risk-card-title">Release Risk Assessment</h3>
        <span className={`risk-badge ${severityClass}`}>{risk.severity}</span>
      </div>

      <div className="risk-score">
        <span>Overall risk score</span>
        <strong className={severityClass}>{risk.riskScore} / 100</strong>
      </div>

      <div
        className={`risk-meter ${severityClass}`}
        role="meter"
        aria-label="Overall risk score"
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={risk.riskScore}
        aria-valuetext={`${risk.riskScore} out of 100 — ${risk.severity}`}
      >
        <div className="risk-meter-fill" style={{ width: `${risk.riskScore}%` }} />
      </div>
      <div className="risk-meter-labels" aria-hidden="true">
        <span>Low risk</span>
        <span>Critical risk</span>
      </div>

      <div className="risk-recommendation">
        <strong>Recommendation</strong>
        <p>{risk.recommendation}</p>
      </div>
    </section>
  )
}

export default RiskAssessmentCard
