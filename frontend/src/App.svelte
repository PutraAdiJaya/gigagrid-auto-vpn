<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import { EventsOn } from '../wailsjs/runtime/runtime';
  import { 
    GetProfiles, GetAllStats, ConnectVPN, DisconnectVPN, 
    DeleteProfile, ConnectAll, DisconnectAll,
    SetUnsavedChanges, ExitApp, HideToTray, SetCloseAction
  } from '../wailsjs/go/main/App';
  import CloseDialog from './lib/CloseDialog.svelte';
  import ConfirmDialog from './lib/ConfirmDialog.svelte';
  import Toasts from './lib/Toasts.svelte';
  import { toast, toastError, confirmDialog, anyDirty, discardAll } from './lib/ui.svelte';
  import VPNList from './lib/VPNList.svelte';
  import VPNModal from './lib/VPNModal.svelte';
  import SettingsModal from './lib/SettingsModal.svelte';
  import type { VPNProfile, VPNStats, CloseChoice } from './lib/types';
  import { Settings, Plus, Play, Square, Minimize2, Shield } from 'lucide-svelte';

  interface CloseRequest {
    unsaved: boolean;
    action: 'ask' | 'tray' | 'exit';
    trayAvailable: boolean;
  }

  let profiles: VPNProfile[] = $state([]);
  let stats: Record<string, VPNStats> = $state({});
  let showVPNModal = $state(false);
  let showSettingsModal = $state(false);
  let editingProfile: VPNProfile | null = $state(null);
  let unsubscribe: () => void;
  let unsubscribeClose: () => void;
  let closePrompt = $state<{ trayAvailable: boolean } | null>(null);

  let hasUnsaved = $derived(anyDirty());
  $effect(() => {
    SetUnsavedChanges(hasUnsaved).catch(() => {});
  });

  onMount(async () => {
    await loadData();
    
    unsubscribe = EventsOn('stats:update', (data: Record<string, VPNStats>) => {
      stats = data;
    });

    unsubscribeClose = EventsOn('app:close-requested', handleCloseRequest);
  });

  onDestroy(() => {
    if (unsubscribe) unsubscribe();
    if (unsubscribeClose) unsubscribeClose();
  });

  async function loadData() {
    profiles = (await GetProfiles()) as unknown as VPNProfile[];
    stats = (await GetAllStats()) as unknown as Record<string, VPNStats>;
  }

  function openAddModal() {
    editingProfile = null;
    showVPNModal = true;
  }

  function openEditModal(profile: VPNProfile) {
    editingProfile = profile;
    showVPNModal = true;
  }

  async function handleVPNSaved() {
    showVPNModal = false;
    await loadData();
  }

  async function handleConnect(id: string) {
    try {
      await ConnectVPN(id);
      toast(`Connecting "${profileName(id)}"`, "info");
    } catch (e) {
      toastError(`Failed to connect "${profileName(id)}"`, e);
    }
  }

  async function handleDisconnect(id: string) {
    try {
      await DisconnectVPN(id);
      toast(`Disconnected "${profileName(id)}"`, 'info');
    } catch (e) {
      toastError(`Failed to disconnect "${profileName(id)}"`, e);
    }
  }

  async function handleDelete(id: string) {
    const name = profileName(id);
    const ok = await confirmDialog({
      title: 'Delete VPN profile?',
      message: `"${name}" will be removed from Windows and its stored credentials deleted. This cannot be undone.`,
      confirmLabel: 'Delete',
      cancelLabel: 'Cancel',
      danger: true,
    });
    if (!ok) return;
    try {
      await DeleteProfile(id);
      await loadData();
      toast(`VPN "${name}" deleted`);
    } catch (e) {
      toastError('Delete failed', e);
    }
  }

  async function handleCloseRequest(req: CloseRequest) {
    if (closePrompt) return;
    if (req.unsaved || anyDirty()) {
      const ok = await confirmDialog({
        title: 'Discard unsaved changes?',
        message: 'A dialog still has unsaved changes. Close it and lose them?',
        confirmLabel: 'Discard',
        cancelLabel: 'Keep editing',
        danger: true,
      });
      if (!ok) return;
      discardAll();
    }
    if (req.action === 'exit') return exitApp();
    if (req.action === 'tray') return minimizeToTray();
    closePrompt = { trayAvailable: req.trayAvailable };
  }

  async function handleCloseChoice(choice: CloseChoice, remember: boolean) {
    closePrompt = null;
    if (choice === 'cancel') return;
    if (remember) {
      try {
        await SetCloseAction(choice);
      } catch (e) {
        toastError('Could not save your choice', e);
      }
    }
    if (choice === 'exit') await exitApp();
    else await minimizeToTray();
  }

  async function exitApp() {
    try {
      await ExitApp();
    } catch (e) {
      toastError('Exit failed', e);
    }
  }

  async function minimizeToTray() {
    try {
      const inTray = await HideToTray();
      if (!inTray) toast('System tray not available — window minimized instead', 'info');
    } catch (e) {
      toastError('Minimize failed', e);
    }
  }

  function profileName(id: string): string {
    return profiles.find((p) => p.id === id)?.name ?? 'VPN';
  }

  async function handleConnectAll() {
    try {
      await ConnectAll();
      toast(`Connecting ${profiles.length} VPN${profiles.length === 1 ? '' : 's'}`, 'info');
    } catch (e) {
      toastError('Connect all failed', e);
    }
  }

  async function handleDisconnectAll() {
    try {
      await DisconnectAll();
      toast('All VPNs disconnected', 'info');
    } catch (e) {
      toastError('Disconnect all failed', e);
    }
  }

  let runningCount = $derived(
    Object.values(stats).filter(s => s.status === 'connected' || s.status === 'connecting' || s.status === 'reconnecting').length
  );
</script>

<div class="app">
  <header class="header">
    <div class="header-left">
      <Shield size={20} class="logo" />
      <h1>VPN Manager</h1>
      {#if runningCount > 0}
        <span class="running-badge">{runningCount} active</span>
      {/if}
    </div>
    <div class="header-actions">
      <button class="btn-icon" onclick={handleConnectAll} title="Connect All">
        <Play size={18} />
      </button>
      <button class="btn-icon" onclick={handleDisconnectAll} title="Disconnect All">
        <Square size={18} />
      </button>
      <button class="btn-icon" onclick={minimizeToTray} title="Minimize to tray">
        <Minimize2 size={18} />
      </button>
      <button class="btn-icon" onclick={() => showSettingsModal = true} title="Settings">
        <Settings size={18} />
      </button>
      <button class="btn-primary" onclick={openAddModal}>
        <Plus size={16} />
        Add VPN
      </button>
    </div>
  </header>

  <main class="main">
    <VPNList 
      {profiles} 
      {stats} 
      onEdit={openEditModal}
      onConnect={handleConnect}
      onDisconnect={handleDisconnect}
      onDelete={handleDelete}
    />
  </main>
</div>

{#if showVPNModal}
  <VPNModal 
    profile={editingProfile}
    onClose={() => showVPNModal = false}
    onSaved={handleVPNSaved}
  />
{/if}

{#if closePrompt}
  <CloseDialog trayAvailable={closePrompt.trayAvailable} {runningCount} onChoose={handleCloseChoice} />
{/if}

<Toasts />
<ConfirmDialog />

{#if showSettingsModal}
  <SettingsModal 
    onClose={() => showSettingsModal = false}
  />
{/if}

<style>
  .app {
    height: 100%;
    display: flex;
    flex-direction: column;
  }

  .header {
    padding: 6px 14px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    border-bottom: 1px solid var(--border);
    background: var(--bg-secondary);
    -webkit-app-region: drag;
  }

  .header-left {
    display: flex;
    align-items: center;
    gap: 10px;
  }

  .header-left :global(.logo) {
    color: var(--accent);
  }

  .header h1 {
    font-size: 15px;
    font-weight: 600;
  }

  .running-badge {
    background: rgba(34, 197, 94, 0.2);
    color: var(--success);
    padding: 4px 8px;
    border-radius: 4px;
    font-size: 12px;
    font-weight: 500;
  }

  .header-actions {
    display: flex;
    align-items: center;
    gap: 4px;
    -webkit-app-region: no-drag;
  }

  .header-actions .btn-primary {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 6px 12px;
  }

  .main {
    flex: 1;
    overflow: auto;
    padding: 10px 14px;
  }
</style>
