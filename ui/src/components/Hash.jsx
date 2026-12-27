import React from 'react'
import CopyButton from './CopyButton.jsx'

export default function Hash({ value, short = true, len = 8 }) {
  if (!value) return <span className="muted">—</span>
  const display = short && value.length > len * 2
    ? value.slice(0, len) + '…' + value.slice(-len)
    : value
  return (
    <span className="hash">
      <span className="val">{display}</span>
      <CopyButton value={value} />
    </span>
  )
}
