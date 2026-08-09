'use client'

import { useEffect, useState } from 'react'
import { fetchStatus, triggerDeploy, isLiveMode, type SystemStatus } from '@/lib/api'

export default function LivePanel() {
  const [status, setStatus] = useState<SystemStatus | null>(null)
  const [version, setVersion] = useState('')
  const [deploying, setDeploying] = useState(false)
  const [result, setResult] = useState<string | null>(null)

  useEffect(() => {
    fetchStatus().then(setStatus)
  }, [])

  async function handleDeploy() {
    setDeploying(true)
    setResult(null)
    const res = await triggerDeploy({
      service: 'payment-service',
      region: 'us-east-1',
      version,
      replicas: 2,
    })
    setResult(res.status === 'accepted' ? `deployed ${version}` : `failed: ${res.error}`)
    setDeploying(false)
    fetchStatus().then(setStatus)
  }

  return (
    <section
      style={{
        background: '#0f1416',
        border: '1px solid #29343d',
        borderRadius: 12,
        padding: 24,
        margin: '48px auto',
        maxWidth: 720,
        color: '#eff4ee',
        fontFamily: 'monospace',
      }}
    >
      <p style={{ fontSize: 12, opacity: 0.6, marginBottom: 12 }}>
        LIVE CONTROL PLANE {isLiveMode ? '(connected)' : '(not configured)'}
      </p>

      {status ? (
        <div style={{ display: 'grid', gap: 8, marginBottom: 20, fontSize: 14 }}>
          <div>ArgoCD: {status.argo.syncStatus} · {status.argo.health}</div>
          <div>Canary: {status.canary.phase} ({status.canary.weight}%/{status.canary.maxWeight}%)</div>
          {status.policies.map((p) => (
            <div key={p.name}>Policy: {p.name} — {p.action}</div>
          ))}
        </div>
      ) : (
        <p style={{ fontSize: 14, opacity: 0.6, marginBottom: 20 }}>
          {isLiveMode ? 'Loading status…' : 'Set NEXT_PUBLIC_API_URL to connect a live backend.'}
        </p>
      )}

      <div style={{ display: 'flex', gap: 12 }}>
        <input
          value={version}
          placeholder="e.g. v1.2"
          onChange={(e) => setVersion(e.target.value)}
          style={{
            background: '#151b1e',
            border: '1px solid #29343d',
            borderRadius: 6,
            padding: '8px 12px',
            color: '#eff4ee',
            fontFamily: 'monospace',
            fontSize: 14,
          }}
        />
        <button
          onClick={handleDeploy}
          disabled={deploying || !isLiveMode}
          style={{
            background: '#d9ff4a',
            color: '#0b1012',
            border: 'none',
            borderRadius: 6,
            padding: '8px 20px',
            fontWeight: 600,
            fontSize: 14,
            cursor: isLiveMode ? 'pointer' : 'not-allowed',
            opacity: deploying || !isLiveMode ? 0.5 : 1,
          }}
        >
          {deploying ? 'Deploying…' : 'Deploy'}
        </button>
      </div>

      {result && <p style={{ marginTop: 12, fontSize: 13 }}>{result}</p>}
    </section>
  )
}
