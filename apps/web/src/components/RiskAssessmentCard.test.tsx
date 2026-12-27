import { describe, expect, it } from 'vitest'
import { render, screen } from '@testing-library/react'
import type { RiskSeverity } from '../types/risk'
import RiskAssessmentCard from './RiskAssessmentCard'

describe('RiskAssessmentCard', () => {
  const levels: { severity: RiskSeverity; score: number }[] = [
    { severity: 'LOW', score: 0 },
    { severity: 'MEDIUM', score: 20 },
    { severity: 'HIGH', score: 52 },
    { severity: 'CRITICAL', score: 100 },
  ]

  it.each(levels)('displays $severity risk with score $score', ({ severity, score }) => {
    render(
      <RiskAssessmentCard
        assessment={{
          riskStatus: 'available',
          risk: {
            riskScore: score,
            severity,
            recommendation: 'Review before release',
          },
        }}
      />,
    )

    expect(screen.getByText(severity)).toBeInTheDocument()
    expect(screen.getByText('Review before release')).toBeInTheDocument()
    expect(screen.getByRole('meter', { name: 'Overall risk score' }))
      .toHaveAttribute('aria-valuenow', String(score))
  })

  it('distinguishes an older report without risk data', () => {
    render(<RiskAssessmentCard assessment={{}} />)

    expect(screen.getByText('Not recorded')).toBeInTheDocument()
    expect(screen.getByText('Risk analysis was not recorded for this report.')).toBeInTheDocument()
    expect(screen.queryByRole('meter')).not.toBeInTheDocument()
  })

  it('shows unavailable risk without a misleading zero score', () => {
    render(<RiskAssessmentCard assessment={{ riskStatus: 'unavailable', risk: null }} />)

    expect(screen.getByText('Unavailable')).toBeInTheDocument()
    expect(screen.getByText(/comparison and consumer impact results are still available/i)).toBeInTheDocument()
    expect(screen.queryByRole('meter')).not.toBeInTheDocument()
  })

  it('handles a missing risk result marked available', () => {
    render(<RiskAssessmentCard assessment={{ riskStatus: 'available', risk: null }} />)

    expect(screen.getByText('Unavailable')).toBeInTheDocument()
    expect(screen.queryByRole('meter')).not.toBeInTheDocument()
  })

  it('rejects an invalid out-of-range score', () => {
    render(
      <RiskAssessmentCard
        assessment={{
          riskStatus: 'available',
          risk: { riskScore: 101, severity: 'CRITICAL', recommendation: 'Do not release' },
        }}
      />,
    )

    expect(screen.getByText('Unavailable')).toBeInTheDocument()
    expect(screen.queryByRole('meter')).not.toBeInTheDocument()
  })
})
