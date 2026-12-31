// Says who asked for something.
import { state } from './store.js';

const client = (id) => state.clients.find((c) => c.id === id);

// who returns a short name and a kind for the origin of a job.
export function who(job) {
  if (job.duty_id) return { name: 'Standing duty', detail: job.duty_id, kind: 'duty' };
  if (job.refresh_id && !job.client_id) return { name: 'The station', detail: 'refresh', kind: 'station' };
  const known = client(job.client_id);
  if (job.agent_id) {
    return { name: `Agent ${job.agent_id}`, detail: [job.run_id, job.team_id && `team ${job.team_id}`, known && `via ${known.name}`].filter(Boolean).join(' · '), kind: 'agent' };
  }
  if (job.client_id === 'owner' || known?.kind === 'owner' || job.client_id === state.me.client_id && state.me.kind === 'owner') {
    return { name: 'Owner', detail: known ? known.name : 'on the station itself', kind: 'owner' };
  }
  return { name: known ? `Client ${known.name}` : `Client ${job.client_id || 'unknown'}`, detail: 'standalone', kind: 'client' };
}

export const grantOf = (job) => state.grants.find((g) => g.id === job.grant_id);
