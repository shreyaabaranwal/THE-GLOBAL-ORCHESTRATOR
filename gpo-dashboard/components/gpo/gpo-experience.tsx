'use client'

import { Canvas, useFrame } from '@react-three/fiber'
import { OrbitControls } from '@react-three/drei'
import { Activity, ArrowDown, ArrowRight, Check, ChevronRight, Circle, GitBranch, Layers3, LockKeyhole, Radio, ShieldCheck, Terminal, Volume2, VolumeX, Zap } from 'lucide-react'
import { useEffect, useMemo, useRef, useState } from 'react'
import * as THREE from 'three'

const phases = [
  { label: 'Declare', kicker: '01 / SOURCE', title: 'A commit becomes an intent.', body: 'GPO reads the desired state from Git, resolves its graph, and turns change into a verifiable plan.', stat: 'a72ef31', accent: '#d9ff4a' },
  { label: 'Prove', kicker: '02 / POLICY', title: 'Policy is a gate, not a dashboard.', body: 'Every manifest is evaluated before it can cross the control plane. No invisible exceptions. No drift by accident.', stat: '2 / 2 passed', accent: '#7ee7ff' },
  { label: 'Route', kicker: '03 / TRAFFIC', title: 'The cluster receives change in measured waves.', body: 'Canary traffic moves through a controlled topology. Health signals decide whether the next node wakes up.', stat: '10% → 50% → 100%', accent: '#ffb86b' },
  { label: 'Observe', kicker: '04 / STATE', title: 'The system explains itself.', body: 'Deployment state, policy state, and runtime state converge into one operational surface.', stat: 'all systems nominal', accent: '#d9ff4a' },
]

function ArchitectureScene({ phase, reduced }: { phase: number; reduced: boolean }) {
  const group = useRef<THREE.Group>(null)
  const nodes = useMemo(() => Array.from({ length: 13 }, (_, i) => ({ x: (i % 5) * 1.15 - 2.3, y: Math.floor(i / 5) * .9 - .8, z: (i % 3) * .55 - .55 })), [])
  useFrame((_, delta) => { if (!group.current || reduced) return; group.current.rotation.y += delta * .035; group.current.rotation.x = THREE.MathUtils.lerp(group.current.rotation.x, phase * -.035, .04) })
  return <group ref={group}>
    <mesh rotation={[0, 0, Math.PI / 2]}><torusGeometry args={[2.8, .012, 8, 80]} /><meshBasicMaterial color="#32404a" /></mesh>
    <mesh rotation={[Math.PI / 2, 0, 0]}><torusGeometry args={[1.8, .018, 8, 64]} /><meshBasicMaterial color={phases[phase].accent} /></mesh>
    {nodes.map((n, i) => <group key={i} position={[n.x, n.y, n.z]}>
      <mesh scale={i === phase + 2 ? 1.35 : 1}><octahedronGeometry args={[.22, 0]} /><meshBasicMaterial color={i <= phase * 3 + 2 ? phases[phase].accent : '#52606c'} wireframe={i > phase * 3 + 2} /></mesh>
      {i < 10 && <mesh position={[.55, -.2, .1]} rotation={[0, 0, -.38]}><boxGeometry args={[.8, .008, .008]} /><meshBasicMaterial color={i < phase * 3 + 2 ? phases[phase].accent : '#29343d'} /></mesh>}
    </group>)}
    <mesh position={[0, 0, .5]}><icosahedronGeometry args={[.5, 1]} /><meshBasicMaterial color="#eff4ee" wireframe transparent opacity={.72} /></mesh>
    <OrbitControls enableZoom={false} enablePan={false} enableRotate={false} />
  </group>
}

function ArchitectureCore({ phase, reduced }: { phase: number; reduced: boolean }) {
  return <div className="core-stage" aria-label="Interactive deployment architecture diagram"><Canvas dpr={[1, 1.5]} camera={{ position: [0, 0, 7], fov: 38 }}><color attach="background" args={['#0b1012']} /><ambientLight intensity={1} /><ArchitectureScene phase={phase} reduced={reduced} /></Canvas><div className="core-overlay"><span className="mono">CONTROL PLANE / LIVE TOPOLOGY</span><strong>{phases[phase].stat}</strong><span className="core-status"><Circle size={7} fill="currentColor" /> phase {String(phase + 1).padStart(2, '0')} active</span></div></div>
}

function Nav({ reduced, setReduced }: { reduced: boolean; setReduced: (v: boolean) => void }) {
  return <header className="os-nav"><a className="os-brand" href="#top"><span className="brand-glyph">G</span><span>GPO <em>/ control plane</em></span></a><nav><a href="#architecture">Architecture</a><a href="#lifecycle">Lifecycle</a><a href="#policies">Policy</a><a href="#observability">Observability</a></nav><button className="motion-toggle" onClick={() => setReduced(!reduced)} aria-pressed={reduced} aria-label="Toggle reduced motion">{reduced ? <VolumeX size={15} /> : <Volume2 size={15} />} {reduced ? 'Still mode' : 'Motion on'}</button></header>
}

export default function GPOExperience() {
  const [phase, setPhase] = useState(0)
  const [reduced, setReduced] = useState(false)
  const [queued, setQueued] = useState(false)
  useEffect(() => { const mq = window.matchMedia('(prefers-reduced-motion: reduce)'); setReduced(mq.matches); const onScroll = () => { const index = Math.min(3, Math.max(0, Math.floor((window.scrollY / Math.max(1, document.body.scrollHeight - window.innerHeight)) * 4))); setPhase(index) }; window.addEventListener('scroll', onScroll, { passive: true }); return () => window.removeEventListener('scroll', onScroll) }, [])
  return <div className="os-shell" id="top"><Nav reduced={reduced} setReduced={setReduced} /><main>
    <section className="os-hero"><div className="hero-copy"><p className="overline"><span className="pulse" /> GPO / PRODUCTION OPERATING SYSTEM</p><h1>Deployment is a <i>state</i>,<br />not a button.</h1><p className="hero-lede">A control plane for teams that treat infrastructure as a living system. GPO turns every change into a traceable path through policy, traffic, and health.</p><a className="text-link" href="#architecture">Enter the control plane <ArrowDown size={15} /></a></div><div className="hero-readout"><div><span className="mono">CURRENT STATE</span><strong>OPERATIONAL</strong></div><div><span className="mono">REGION</span><strong>us-east-1</strong></div><div><span className="mono">RELEASE</span><strong>v2.8.4</strong></div><div><span className="mono">UPTIME</span><strong>99.998%</strong></div></div><div className="hero-gridline" /></section>
    <section className="architecture-section" id="architecture"><div className="section-rail"><span className="mono">01 — THE CORE</span><span>Scroll to move through the system</span></div><div className="architecture-layout"><div className="architecture-copy"><p className="overline">A SYSTEM WITH MEMORY</p><h2>The graph is the interface.</h2><p>GPO makes the invisible path visible: source, policy, workload, traffic, and the signals that connect them.</p><div className="phase-list">{phases.map((item, i) => <button key={item.label} className={phase === i ? 'active' : ''} onClick={() => { setPhase(i); document.getElementById('lifecycle')?.scrollIntoView({ behavior: reduced ? 'auto' : 'smooth' }) }}><span className="mono">{item.kicker}</span><strong>{item.label}</strong><ChevronRight size={15} /></button>)}</div></div><ArchitectureCore phase={phase} reduced={reduced} /></div></section>
    <section className="lifecycle-section" id="lifecycle"><div className="section-rail"><span className="mono">02 — THE LIFECYCLE</span><span>Every transition has a reason</span></div><div className="lifecycle-grid">{phases.map((item, i) => <article className={`life-card ${phase === i ? 'selected' : ''}`} key={item.label} onMouseEnter={() => setPhase(i)}><span className="mono">{item.kicker}</span><div className="life-number">0{i + 1}</div><h3>{item.title}</h3><p>{item.body}</p><div className="life-footer"><span className="mono">{item.stat}</span><ArrowRight size={15} /></div></article>)}</div></section>
    <section className="signal-section" id="observability"><div className="signal-content"><p className="overline">03 — SIGNALS, NOT NOISE</p><h2>One surface for<br /><i>the whole truth.</i></h2><p>Observe runtime health beside the decision that caused it. The system keeps its chain of custody.</p><div className="signal-list"><span><Activity size={16} /> Runtime health <b>nominal</b></span><span><ShieldCheck size={16} /> Policy checks <b>2 / 2 passed</b></span><span><Radio size={16} /> Canary traffic <b>100% rolled out</b></span></div></div><div className="signal-console"><div className="console-head"><span><span className="console-dot" /> LIVE / events</span><span className="mono">eks-prod</span></div>{['policy.validate', 'manifest.generate', 'traffic.promote', 'health.converge'].map((x, i) => <div className="console-row" key={x}><span className="mono">0{i + 1}</span><span>{x}</span><b>{i === 3 ? 'complete' : 'verified'}</b><span className="mono">{i + 1}2:{i}4:{i}8</span></div>)}</div></section>
    <section className="closing-section" id="policies"><div className="closing-mark"><LockKeyhole size={28} /></div><p className="overline">THE LAST LINE OF DEFENSE</p><h2>Make the safe path<br />the <i>fastest</i> path.</h2><p>GPO is the operating layer between what your team intends and what production becomes.</p><button className={`primary-action ${queued ? 'queued' : ''}`} onClick={() => setQueued(true)}>{queued ? <><Check size={16} /> Access request queued</> : <><Zap size={16} fill="currentColor" /> Request control plane access</>}</button></section>
  </main><footer className="os-footer"><span className="os-brand"><span className="brand-glyph">G</span> GPO</span><span className="mono">BUILD a72ef31 / ALL SYSTEMS OPERATIONAL</span><span className="mono">© 2026</span></footer></div>
}

export { GPOExperience }
