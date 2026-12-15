export type SettingsRoleKey = 'viewer' | 'contributor' | 'admin' | 'owner'

/**
 * Workspace-scoped settings access policy.
 *
 * Keep this as the single frontend source of truth for both the complete
 * Settings navigation and any shortcuts that lead into it. Backend route
 * guards remain authoritative.
 */
export const SETTINGS_SECTION_MIN_ROLE: Record<string, SettingsRoleKey> = {
  general: 'viewer',
  weknoracloud: 'admin',
  // Fork #1: model management is an admin surface — members pick models in
  // the chat/agent pickers, not in settings.
  models: 'admin',
  websearch: 'admin',
  chathistory: 'admin',
  // Fork #1 second round: vector-store and storage-backend management is
  // system-admin only — the deployment provides pgvector + System MINIO;
  // workspace members configure nothing here. KB-level store pickers keep
  // working with stripped connection data. (Entries live in
  // SYSTEM_ADMIN_SETTINGS_SECTIONS.)
  parser: 'admin',
  // Sandbox config moved to SYSTEM_ADMIN_SETTINGS_SECTIONS (fork #1):
  // sandbox backends are deployment host topology.
  // Install writes a root shell into the sandbox image every session of
  // that config boots. Same Admin+ bar as the sandbox editor itself.
  skills: 'admin',
  mcp: 'admin',
  system: 'viewer',
  userprofile: 'viewer',
  browserconnection: 'viewer',
  tenant: 'viewer',
  members: 'viewer',
  mymemory: 'viewer',
  memory: 'admin',
  // Fork #1: default model fallbacks are the workspace admin's surface.
  defaults: 'admin',
  // Everyone sets their own preferences; the workspace part is Admin+ inside.
  assistant: 'viewer',
  // Every member fills in their own environment variables; the workspace-wide
  // values stay on the Admin+ skills page.
  envvars: 'viewer',
}

/**
 * A management-labelled avatar shortcut has a stricter threshold than the
 * corresponding read-only Settings page.
 */
export const SETTINGS_MANAGEMENT_SHORTCUT_MIN_ROLE = {
  members: 'owner',
  models: 'admin',
} as const satisfies Record<string, SettingsRoleKey>

export const SYSTEM_ADMIN_SETTINGS_SECTIONS = new Set([
  'system-global',
  'model-catalog',
  'runtime-queues',
  'platform-api-keys',
  'system-audit-log',
  // Fork #1: sandbox backends are deployment host topology (Docker daemon
  // endpoints, E2B/Cube control planes) — system admin only.
  'sandbox',
  // Fork #1 second round: storage-backend and vector-store management moved
  // here — env-sourced rows are deployment assets and the management surface
  // is host topology (endpoints, docker service paths).
  'storage',
  'vectorstore',
])
