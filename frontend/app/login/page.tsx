'use client';

import { useState } from 'react';

export default function LoginPage() {
  const [email, setEmail] = useState('');
  const [sent, setSent] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!email.trim()) return;
    setLoading(true);
    setError('');

    try {
      const res = await fetch('/api/auth/magic-link', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email: email.trim().toLowerCase() }),
      });
      if (!res.ok) {
        const data = await res.json();
        throw new Error(data.error || 'Failed to send magic link');
      }
      setSent(true);
    } catch (err: any) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="login-page">
      <div className="login-card">
        <h1>D&D Voice DM</h1>
        <p className="login-subtitle">Enter your email to begin your adventure</p>

        {!sent ? (
          <form onSubmit={handleSubmit}>
            <div className="cc-field">
              <input
                type="email"
                value={email}
                onChange={e => setEmail(e.target.value)}
                placeholder="adventurer@email.com"
                autoFocus
                required
              />
            </div>
            {error && <p className="login-error">{error}</p>}
            <button type="submit" className="login-btn" disabled={loading || !email.trim()}>
              {loading ? 'Sending...' : 'Send Magic Link'}
            </button>
          </form>
        ) : (
          <div className="login-sent">
            <div className="login-sent-icon">&#9993;</div>
            <p>Check your email!</p>
            <p className="login-sent-detail">
              We sent a sign-in link to <strong>{email}</strong>
            </p>
            <button className="login-retry" onClick={() => setSent(false)}>
              Use a different email
            </button>
          </div>
        )}
      </div>
    </div>
  );
}
