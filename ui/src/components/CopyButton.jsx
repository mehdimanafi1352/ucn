import React, { useState } from 'react'

export default function CopyButton({ value }) {
  const [copied, setCopied] = useState(false)
  async function copy() {
    try {
      await navigator.clipboard.writeText(value)
      setCopied(true)
      setTimeout(() => setCopied(false), 1500)
    } catch {}
  }
  return (
    <button className={`copy-btn ${copied ? 'copied' : ''}`} onClick={copy} title="کپی">
      {copied ? '✓' : '📋'}
    </button>
  )
}
