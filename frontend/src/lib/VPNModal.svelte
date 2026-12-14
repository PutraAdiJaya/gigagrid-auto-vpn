<script lang="ts">
  import type { VPNProfile } from './types';
  import { TunnelTypes, AuthMethods, EncryptionLevels } from './types';
  import { CreateProfile, UpdateProfile } from '../../wailsjs/go/main/App';
  import { X } from 'lucide-svelte';
  import { modalGuard, toast } from './ui.svelte';

  interface Props {
    profile: VPNProfile | null;
    onClose: () => void;
    onSaved: () => void;
  }

  let { profile, onClose, onSaved }: Props = $props();

  let activeTab = $state('connection');
  let saving = $state(false);
  let error = $state('');

  let name = $state(profile?.name || '');
  let serverAddress = $state(profile?.serverAddress || '');
  let tunnelType = $state(profile?.tunnelType || 'Automatic');
  let authMethod = $state(profile?.authMethod || 'MSChapv2');
  let encryptionLevel = $state(profile?.encryptionLevel || 'Required');
  let l2tpPsk = $state('');
  let splitTunneling = $state(profile?.splitTunneling || false);
  let rememberCredentials = $state(profile?.rememberCredentials ?? true);
  let dnsSuffix = $state(profile?.dnsSuffix || '');
  let username = $state(profile?.username || '');
  let password = $state('');
  let autoStart = $state(profile?.autoStart || false);
  let autoReconnect = $state(profile?.autoReconnect ?? true);
  let allUserProfile = $state(profile?.allUserProfile || false);

  function snapshot() {
    return JSON.stringify([
      name, serverAddress, tunnelType, authMethod, encryptionLevel, l2tpPsk,
      splitTunneling, rememberCredentials, dnsSuffix, username, password,
      autoStart, autoReconnect, allUserProfile,
    ]);
  }
  const initialSnapshot = snapshot();
  const guard = modalGuard(() => !saving && snapshot() !== initialSnapshot, () => onClose());

  async function handleSubmit() {
    error = '';
    saving = true;

    try {
      if (!name || !serverAddress) {
        throw new Error('Name and server address are required');
      }

      const input = {
        id: profile?.id || '',
        name,
        serverAddress,
        tunnelType,
        authMethod,
        encryptionLevel,
        l2tpPsk,
        splitTunneling,
        rememberCredentials,
        dnsSuffix,
        username,
        password,
        autoStart,
        autoReconnect,
        allUserProfile,
      };

      if (profile) {
        await UpdateProfile(input);
        toast(`VPN "${name}" updated`);
      } else {
        await CreateProfile(input);
        toast(`VPN "${name}" created`);
      }

      guard.closeNow();
      onSaved();
    } catch (e: any) {
      error = String(e?.message ?? e) || 'Failed to save VPN profile';
      toast(`Could not save VPN: ${error}`, 'error');
    } finally {
      saving = false;
    }
  }
</script>

<svelte:window onkeydown={guard.keydown} />

<!-- svelte-ignore a11y_click_events_have_key_events a11y_no_static_element_interactions -->
<div class="modal-overlay" onmousedown={guard.overlayMousedown} onclick={guard.overlayClick}>
  <!-- svelte-ignore a11y_click_events_have_key_events a11y_no_static_element_interactions -->
  <div class="modal" onclick={(e) => e.stopPropagation()}>
    <div class="modal-header">
      <h2>{profile ? 'Edit VPN' : 'New VPN'}</h2>
      <button class="btn-icon" onclick={guard.requestClose} title="Close">
        <X size={18} />
      </button>
    </div>

    <div class="tabs">
      <button class="tab" class:active={activeTab === 'connection'} onclick={() => activeTab = 'connection'}>
        Connection
      </button>
      <button class="tab" class:active={activeTab === 'authentication'} onclick={() => activeTab = 'authentication'}>
        Authentication
      </button>
      <button class="tab" class:active={activeTab === 'options'} onclick={() => activeTab = 'options'}>
        Options
      </button>
    </div>

    <form onsubmit={(e) => { e.preventDefault(); handleSubmit(); }}>
      <div class="modal-body">
        {#if error}
          <div class="error-banner">{error}</div>
        {/if}

        {#if activeTab === 'connection'}
          <div class="form-group">
            <label for="name">Profile Name</label>
            <input id="name" type="text" bind:value={name} placeholder="Work VPN" />
          </div>

          <div class="form-group">
            <label for="serverAddress">Server Address</label>
            <input id="serverAddress" type="text" bind:value={serverAddress} placeholder="vpn.example.com" />
          </div>

          <div class="form-row">
            <div class="form-group">
              <label for="tunnelType">Tunnel Type</label>
              <select id="tunnelType" bind:value={tunnelType}>
                {#each TunnelTypes as t}
                  <option value={t.value}>{t.label}</option>
                {/each}
              </select>
              {#if tunnelType === 'Automatic'}
                <span class="hint">Automatic may not work with all servers. Try PPTP or L2TP if connection fails.</span>
              {/if}
            </div>
            <div class="form-group">
              <label for="encryptionLevel">Encryption</label>
              <select id="encryptionLevel" bind:value={encryptionLevel}>
                {#each EncryptionLevels as e}
                  <option value={e.value}>{e.label}</option>
                {/each}
              </select>
            </div>
          </div>

          {#if tunnelType === 'L2tp'}
            <div class="form-group">
              <label for="l2tpPsk">L2TP Pre-shared Key</label>
              <input id="l2tpPsk" type="password" bind:value={l2tpPsk} placeholder="Pre-shared key for L2TP" />
            </div>
          {/if}

          <div class="form-group">
            <label for="dnsSuffix">DNS Suffix (optional)</label>
            <input id="dnsSuffix" type="text" bind:value={dnsSuffix} placeholder="corp.example.com" />
          </div>
        {/if}

        {#if activeTab === 'authentication'}
          <div class="form-group">
            <label for="authMethod">Authentication Method</label>
            <select id="authMethod" bind:value={authMethod}>
              {#each AuthMethods as m}
                <option value={m.value}>{m.label}</option>
              {/each}
            </select>
          </div>

          <div class="form-group">
            <label for="username">Username</label>
            <input id="username" type="text" bind:value={username} placeholder="DOMAIN\username or user@domain" />
          </div>

          <div class="form-group">
            <label for="password">Password</label>
            <input id="password" type="password" bind:value={password} placeholder={profile ? 'Leave empty to keep existing' : 'Enter password'} />
          </div>

          <div class="form-group">
            <div class="checkbox-wrapper">
              <input id="rememberCredentials" type="checkbox" bind:checked={rememberCredentials} />
              <label for="rememberCredentials">Remember credentials</label>
            </div>
          </div>
        {/if}

        {#if activeTab === 'options'}
          <div class="form-group">
            <div class="checkbox-wrapper">
              <input id="autoStart" type="checkbox" bind:checked={autoStart} />
              <label for="autoStart">Auto-connect when app starts</label>
            </div>
          </div>

          <div class="form-group">
            <div class="checkbox-wrapper">
              <input id="autoReconnect" type="checkbox" bind:checked={autoReconnect} />
              <label for="autoReconnect">Auto-reconnect on disconnect</label>
            </div>
          </div>

          <div class="form-group">
            <div class="checkbox-wrapper">
              <input id="splitTunneling" type="checkbox" bind:checked={splitTunneling} />
              <label for="splitTunneling">Enable split tunneling</label>
            </div>
            <span class="hint">When enabled, only VPN-destined traffic goes through the VPN</span>
          </div>

          {#if !profile}
            <div class="form-group">
              <div class="checkbox-wrapper">
                <input id="allUserProfile" type="checkbox" bind:checked={allUserProfile} />
                <label for="allUserProfile">Create as all-user profile (requires admin)</label>
              </div>
              <span class="hint">All-user profiles are available to all users on this computer</span>
            </div>
          {/if}
        {/if}
      </div>

      <div class="modal-footer">
        <button type="button" class="btn-secondary" onclick={guard.requestClose}>Cancel</button>
        <button type="submit" class="btn-primary" disabled={saving}>
          {saving ? 'Saving...' : (profile ? 'Update' : 'Create')}
        </button>
      </div>
    </form>
  </div>
</div>

<style>
  .error-banner {
    background: rgba(239, 68, 68, 0.1);
    border: 1px solid var(--error);
    color: var(--error);
    padding: 12px;
    border-radius: var(--radius);
    margin-bottom: 16px;
    font-size: 13px;
  }

  .hint {
    display: block;
    font-size: 11px;
    color: var(--text-muted);
    margin-top: 4px;
  }
</style>
