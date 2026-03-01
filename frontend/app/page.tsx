'use client';

import { useState, useEffect } from 'react';
import {
  MagnifyingGlassIcon,
  ShieldCheckIcon,
  ExclamationTriangleIcon,
} from '@heroicons/react/24/outline';

interface Endpoint {
  url: string;
  status_code: number;
  title: string;
  risk_score: number;
  quality_score: number;
  tool_type: string;
  tags: string[];
}

interface Stats {
  total: number;
  gold: number;
  secrets: number;
  high_risk: number;
}

export default function Dashboard() {
  const [search, setSearch] = useState('');
  const [endpoints, setEndpoints] = useState<Endpoint[]>([]);
  const [stats, setStats] = useState<Stats>({ total: 0, gold: 0, secrets: 0, high_risk: 0 });
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    fetchStats();
  }, []);

  const fetchStats = async () => {
    try {
      const response = await fetch('/api/stats');
      const data = await response.json();
      setStats(data);
    } catch (error) {
      console.error('Failed to fetch stats:', error);
    }
  };

  const handleSearch = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    try {
      const response = await fetch(`/api/search?q=${encodeURIComponent(search)}`);
      const data = await response.json();
      setEndpoints(data.endpoints || []);
    } catch (error) {
      console.error('Search failed:', error);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen p-8">
      <header className="mb-8">
        <h1 className="text-4xl font-bold mb-2">🐙 ApiKraken</h1>
        <p className="text-gray-400">O Shodan das APIs - Descubra endpoints expostos</p>
      </header>

      <form onSubmit={handleSearch} className="mb-8">
        <div className="flex gap-4">
          <input
            type="text"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Buscar endpoints... (ex: /api/v1/users, GraphQL, Spring Boot)"
            className="flex-1 px-4 py-3 rounded-lg bg-gray-800 border border-gray-700 focus:border-kraken-500 focus:outline-none"
          />
          <button
            type="submit"
            disabled={loading}
            className="px-6 py-3 bg-kraken-600 hover:bg-kraken-700 rounded-lg font-medium flex items-center gap-2 disabled:opacity-50"
          >
            <MagnifyingGlassIcon className="w-5 h-5" />
            {loading ? 'Buscando...' : 'Buscar'}
          </button>
        </div>
      </form>

      <div className="grid grid-cols-4 gap-4 mb-8">
        <StatCard
          title="Total Endpoints"
          value={stats.total}
          icon=<MagnifyingGlassIcon className="w-6 h-6" />
        />
        <StatCard
          title="Gold APIs"
          value={stats.gold}
          icon=<ShieldCheckIcon className="w-6 h-6 text-green-400" />
        />
        <StatCard
          title="Secrets Found"
          value={stats.secrets}
          icon=<ExclamationTriangleIcon className="w-6 h-6 text-yellow-400" />
        />
        <StatCard
          title="High Risk"
          value={stats.high_risk}
          icon=<ExclamationTriangleIcon className="w-6 h-6 text-red-400" />
        />
      </div>

      <div className="bg-gray-800 rounded-lg overflow-hidden">
        <table className="w-full">
          <thead className="bg-gray-900">
            <tr>
              <th className="px-4 py-3 text-left">URL</th>
              <th className="px-4 py-3 text-left">Status</th>
              <th className="px-4 py-3 text-left">Type</th>
              <th className="px-4 py-3 text-left">Risk</th>
              <th className="px-4 py-3 text-left">Quality</th>
              <th className="px-4 py-3 text-left">Tags</th>
            </tr>
          </thead>
          <tbody>
            {endpoints.map((ep, idx) => (
              <tr key={idx} className="border-t border-gray-700 hover:bg-gray-750">
                <td className="px-4 py-3 font-mono text-sm truncate max-w-md">{ep.url}</td>
                <td className="px-4 py-3">
                  <span
                    className={`px-2 py-1 rounded text-xs ${
                      ep.status_code === 200
                        ? 'bg-green-900 text-green-300'
                        : 'bg-yellow-900 text-yellow-300'
                    }`}
                  >
                    {ep.status_code}
                  </span>
                </td>
                <td className="px-4 py-3">{ep.tool_type}</td>
                <td className="px-4 py-3">
                  <RiskBadge score={ep.risk_score} />
                </td>
                <td className="px-4 py-3">{ep.quality_score.toFixed(1)}</td>
                <td className="px-4 py-3">
                  <div className="flex gap-1 flex-wrap">
                    {ep.tags?.map((tag, i) => (
                      <span key={i} className="px-2 py-1 bg-gray-700 rounded text-xs">
                        {tag}
                      </span>
                    ))}
                  </div>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}

function StatCard({ title, value, icon }: { title: string; value: number; icon: React.ReactNode }) {
  return (
    <div className="bg-gray-800 p-4 rounded-lg">
      <div className="flex items-center justify-between mb-2">
        <span className="text-gray-400 text-sm">{title}</span>
        {icon}
      </div>
      <div className="text-2xl font-bold">{value.toLocaleString()}</div>
    </div>
  );
}

function RiskBadge({ score }: { score: number }) {
  let color = 'bg-green-900 text-green-300';
  if (score >= 7) color = 'bg-red-900 text-red-300';
  else if (score >= 4) color = 'bg-yellow-900 text-yellow-300';

  return <span className={`px-2 py-1 rounded text-xs ${color}`}>{score.toFixed(1)}</span>;
}
