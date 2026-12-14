export interface VPNProfile {
  id: string;
  name: string;
  serverAddress: string;
  tunnelType: 'Automatic' | 'Ikev2' | 'Sstp' | 'L2tp' | 'Pptp';
  authMethod: 'MSChapv2' | 'Eap' | 'Pap' | 'Chap';
  encryptionLevel: 'Optional' | 'Required' | 'Maximum' | 'NoEncryption';
  l2tpPsk?: string;
  splitTunneling: boolean;
  rememberCredentials: boolean;
  dnsSuffix?: string;
  username?: string;
  autoStart: boolean;
  autoReconnect: boolean;
  allUserProfile: boolean;
  createdAt?: string;
  updatedAt?: string;
}

export interface VPNStats {
  id: string;
  status: 'stopped' | 'connecting' | 'connected' | 'reconnecting' | 'error';
  bytesIn: number;
  bytesOut: number;
  startedAt?: string;
  lastError?: string;
  lastErrorAt?: string;
  reconnectCount: number;
  uptimeSeconds: number;
  assignedIp?: string;
  serverIp?: string;
}

export interface AppSettings {
  minimizeToTray: boolean;
  startMinimized: boolean;
  startOnBoot: boolean;
  closeAction?: 'ask' | 'tray' | 'exit';
}

export type CloseChoice = 'tray' | 'exit' | 'cancel';

export const TunnelTypes = [
  { value: 'Automatic', label: 'Automatic' },
  { value: 'Ikev2', label: 'IKEv2' },
  { value: 'Sstp', label: 'SSTP' },
  { value: 'L2tp', label: 'L2TP/IPsec with PSK' },
  { value: 'Pptp', label: 'PPTP' },
] as const;

export const AuthMethods = [
  { value: 'MSChapv2', label: 'MSCHAPv2' },
  { value: 'Eap', label: 'EAP' },
  { value: 'Pap', label: 'PAP' },
  { value: 'Chap', label: 'CHAP' },
] as const;

export const EncryptionLevels = [
  { value: 'Optional', label: 'Optional' },
  { value: 'Required', label: 'Required' },
  { value: 'Maximum', label: 'Maximum' },
  { value: 'NoEncryption', label: 'No Encryption' },
] as const;
