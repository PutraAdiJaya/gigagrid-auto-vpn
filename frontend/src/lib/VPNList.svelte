<script lang="ts">
  import type { VPNProfile, VPNStats } from './types';
  import { Play, Square, Pencil, Trash2, RefreshCw, Server, Shield, Wifi } from 'lucide-svelte';

  interface Props {
    profiles: VPNProfile[];
    stats: Record<string, VPNStats>;
    onEdit: (profile: VPNProfile) => void;
    onConnect: (id: string) => void;
    onDisconnect: (id: string) => void;
    onDelete: (id: string) => void;
  }

  let { profiles, stats, onEdit, onConnect, onDisconnect, onDelete }: Props = $props();

  function formatBytes(bytes: number): string {
    if (bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i];
  }

  function formatUptime(seconds: number): string {
    if (seconds === 0) return '-';
    const h = Math.floor(seconds / 3600);
    const m = Math.floor((seconds % 3600) / 60);
    const s = seconds % 60;
    if (h > 0) return `${h}h ${m}m`;
    if (m > 0) return `${m}m ${s}s`;
    return `${s}s`;
  }

  function getStatusText(status: string): string {
    switch (status) {
      case 'connected': return 'Connected';
      case 'connecting': return 'Connecting...';
      case 'reconnecting': return 'Reconnecting...';
      case 'error': return 'Error';
      default: return 'Stopped';
    }
  }

  function getProfileStats(id: string): VPNStats {
    return stats[id] || { status: 'stopped', bytesIn: 0, bytesOut: 0, reconnectCount: 0, uptimeSeconds: 0, id };
  }

  function isRunning(id: string): boolean {
    const s = getProfileStats(id);
    return s.status === 'connected' || s.status === 'connecting' || s.status === 'reconnecting';
  }

  function getTunnelTypeBadge(type: string): string {
    switch (type) {
      case 'Ikev2': return 'ikev2';
      case 'Sstp': return 'sstp';
      case 'L2tp': return 'l2tp';
      case 'Pptp': return 'pptp';
      default: return 'automatic';
    }
  }
</script>

{#if profiles.length === 0}
  <div class="empty-state">
    <Shield size={48} />
    <p>No VPN profiles yet</p>
    <p class="hint">Click "Add VPN" to create your first VPN connection</p>
  </div>
{:else}
  <div class="vpn-grid">
    {#each profiles as profile (profile.id)}
      <div class="vpn-card" class:running={isRunning(profile.id)} class:error={getProfileStats(profile.id).status === 'error'}>
        <div class="card-header">
          <div class="card-title">
            <span class="status-dot status-{getProfileStats(profile.id).status}"></span>
            <h3>{profile.name}</h3>
          </div>
          <span class="badge badge-{getTunnelTypeBadge(profile.tunnelType)}">{profile.tunnelType}</span>
        </div>

        <div class="card-body">
          <div class="server-info">
            <Server size={14} />
            <span>{profile.serverAddress}</span>
          </div>

          {#if isRunning(profile.id) || getProfileStats(profile.id).status === 'error'}
            <div class="stats-row">
              <div class="stat">
                <span class="stat-label">Status</span>
                <span class="stat-value">{getStatusText(getProfileStats(profile.id).status)}</span>
              </div>
              <div class="stat">
                <span class="stat-label">Uptime</span>
                <span class="stat-value">{formatUptime(getProfileStats(profile.id).uptimeSeconds)}</span>
              </div>
              {#if getProfileStats(profile.id).reconnectCount > 0}
                <div class="stat">
                  <span class="stat-label">Reconnects</span>
                  <span class="stat-value">{getProfileStats(profile.id).reconnectCount}</span>
                </div>
              {/if}
            </div>
            {#if getProfileStats(profile.id).assignedIp}
              <div class="stats-row">
                <div class="stat wide">
                  <span class="stat-label">Assigned IP</span>
                  <span class="stat-value">{getProfileStats(profile.id).assignedIp}</span>
                </div>
              </div>
            {/if}
            <div class="stats-row">
              <div class="stat wide">
                <span class="stat-label">Traffic</span>
                <span class="stat-value">↓{formatBytes(getProfileStats(profile.id).bytesIn)} / ↑{formatBytes(getProfileStats(profile.id).bytesOut)}</span>
              </div>
            </div>
            {#if getProfileStats(profile.id).lastError}
              <div class="error-msg">{getProfileStats(profile.id).lastError}</div>
            {/if}
            {#if profile.tunnelType === 'Automatic' && (getProfileStats(profile.id).lastError?.includes('tunnel') || getProfileStats(profile.id).lastError?.includes('800'))}
              <div class="hint-msg">Tip: Try changing tunnel type to PPTP or L2TP</div>
            {/if}
          {:else}
            <div class="info-row">
              <Wifi size={14} />
              <span>Auth: {profile.authMethod}</span>
              {#if profile.splitTunneling}
                <span class="split-badge">Split</span>
              {/if}
            </div>
            {#if profile.tunnelType === 'Automatic'}
              <div class="hint-msg small">Automatic may not work with all servers. Try a specific tunnel type if connection fails.</div>
            {/if}
          {/if}
        </div>

        <div class="card-footer">
          <div class="card-actions">
            {#if isRunning(profile.id)}
              <button class="btn-icon" onclick={() => onDisconnect(profile.id)} title="Disconnect">
                <Square size={16} />
              </button>
            {:else}
              <button class="btn-icon" onclick={() => onConnect(profile.id)} title="Connect">
                <Play size={16} />
              </button>
            {/if}
            <button class="btn-icon" onclick={() => onEdit(profile)} title="Edit">
              <Pencil size={16} />
            </button>
            <button class="btn-icon" onclick={() => onDelete(profile.id)} title="Delete" disabled={isRunning(profile.id)}>
              <Trash2 size={16} />
            </button>
          </div>
          <div class="card-badges">
            {#if profile.autoStart}
              <span class="mini-badge">Auto</span>
            {/if}
            {#if profile.autoReconnect}
              <span class="mini-badge"><RefreshCw size={10} /></span>
            {/if}
          </div>
        </div>
      </div>
    {/each}
  </div>
{/if}

<style>
  .empty-state {
    text-align: center;
    padding: 40px 20px;
  }

  .empty-state p {
    margin-top: 8px;
  }

  .empty-state .hint {
    color: var(--text-muted);
    font-size: 13px;
  }

  .vpn-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(330px, 1fr));
    gap: 10px;
  }

  .vpn-card {
    background: var(--bg-secondary);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    overflow: hidden;
    transition: border-color 0.2s;
  }

  .vpn-card:hover {
    border-color: var(--text-muted);
  }

  .vpn-card.running {
    border-color: var(--success);
  }

  .vpn-card.error {
    border-color: var(--error);
  }

  .card-header {
    padding: 8px 12px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    border-bottom: 1px solid var(--border);
  }

  .card-title {
    display: flex;
    align-items: center;
    gap: 10px;
  }

  .card-title h3 {
    font-size: 14px;
    font-weight: 600;
  }

  .card-body {
    padding: 8px 12px;
  }

  .server-info {
    display: flex;
    align-items: center;
    gap: 6px;
    font-size: 12px;
    color: var(--text-secondary);
    padding: 4px 8px;
    background: var(--bg-primary);
    border-radius: 6px;
    margin-bottom: 6px;
  }

  .info-row {
    display: flex;
    align-items: center;
    gap: 6px;
    font-size: 12px;
    color: var(--text-secondary);
  }

  .split-badge {
    background: rgba(59, 130, 246, 0.2);
    color: #60a5fa;
    padding: 2px 6px;
    border-radius: 4px;
    font-size: 10px;
    text-transform: uppercase;
  }

  .stats-row {
    display: flex;
    gap: 12px;
    margin-top: 6px;
  }

  .stat {
    flex: 1;
  }

  .stat.wide {
    flex: 2;
  }

  .stat-label {
    display: block;
    font-size: 10px;
    color: var(--text-muted);
    text-transform: uppercase;
    margin-bottom: 2px;
  }

  .stat-value {
    font-size: 13px;
    color: var(--text-primary);
  }

  .error-msg {
    font-size: 12px;
    color: var(--error);
    padding: 6px 8px;
    background: rgba(239, 68, 68, 0.1);
    border-radius: 4px;
    margin-top: 6px;
  }

  .hint-msg {
    font-size: 11px;
    color: var(--warning, #f59e0b);
    padding: 4px 8px;
    background: rgba(245, 158, 11, 0.1);
    border-radius: 4px;
    margin-top: 4px;
  }

  .hint-msg.small {
    font-size: 10px;
    color: var(--text-muted);
    background: transparent;
    padding: 2px 0;
  }

  .card-footer {
    padding: 4px 10px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    border-top: 1px solid var(--border);
    background: var(--bg-primary);
  }

  .card-actions {
    display: flex;
    gap: 4px;
  }

  .card-badges {
    display: flex;
    gap: 6px;
  }

  .mini-badge {
    display: flex;
    align-items: center;
    gap: 4px;
    padding: 2px 6px;
    background: var(--bg-tertiary);
    border-radius: 4px;
    font-size: 10px;
    color: var(--text-secondary);
    text-transform: uppercase;
  }
</style>
