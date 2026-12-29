export interface AuthStatus {
  pin_configured: boolean
  authenticated: boolean
}

export interface Conversation {
  id: string
  title: string
  status: string
  message_count: number
  created_at: string
  updated_at: string
}

export interface Message {
  id: string
  conversation_id: string
  role: 'user' | 'assistant' | 'system'
  content: string
  metadata?: Record<string, unknown>
  parent_message_id?: string
  created_at: string
}

export interface ConversationDetail {
  conversation: Conversation
  messages: Message[]
}

export interface Memory {
  id: string
  content: string
  category: string
  source_type: string
  source_conversation_id?: string
  source_message_id?: string
  provenance?: Record<string, unknown>
  confidence: number
  importance: number
  sensitivity: string
  permission_scope: string
  status: string
  revision: number
  access_count: number
  last_accessed_at?: string
  expires_at?: string
  created_at: string
  updated_at: string
  score?: number
}

export interface MemoryRevision {
  id: string
  memory_id: string
  revision: number
  content: string
  category: string
  confidence: number
  importance: number
  sensitivity: string
  permission_scope: string
  status: string
  reason: string
  actor: string
  created_at: string
}

export interface MemoryRelation {
  id: string
  from_memory_id: string
  to_memory_id: string
  relation_type: string
  created_at: string
}

export interface MemoryDetail {
  memory: Memory
  revisions: MemoryRevision[]
  relations: MemoryRelation[]
}

export interface ChatTurnResponse {
  conversation_id: string
  user_message: Message
  assistant_message: Message
  ai_task: {
    id: string
    status: string
    attempts: number
    provider: string
    model: string
    latency_ms: number
    fallbacks: string[]
    behavior_hint?: Record<string, unknown>
  }
  memory: {
    stored: Memory[]
    skipped: { content: string; reason: string }[]
  }
}

export interface FixedCoreIdentity {
  name: string
  role: string
  philosophy: string
  language: string
  style: string
  traits: string[]
}

export interface AdaptiveProfile {
  tone: string
  humor_level: number
  warmth: number
  verbosity: number
  teasing: number
  formality: number
  expressiveness: number
  curiosity: number
}

export interface PersonalityVersion {
  id: string
  version: number
  adaptive: AdaptiveProfile
  active: boolean
  created_by: string
  created_at: string
}

export interface EffectiveProfile {
  fixed_core: FixedCoreIdentity
  adaptive: AdaptiveProfile
  version: number
  updated_at: string
}

export interface PersonalityResponse {
  fixed_core_identity: FixedCoreIdentity
  effective: EffectiveProfile
  versions: PersonalityVersion[]
}

export interface BehaviorSettings {
  proactive_initiation: boolean
  activity_companionship: boolean
  expressive_reactions: boolean
  context_awareness: boolean
  contextual_suggestions: boolean
  project_followup: boolean
  background_awareness: boolean
  interaction_continuity: boolean
}

export interface QuietHours {
  enabled: boolean
  start: string
  end: string
  timezone: string
}

export interface BehaviorProfile {
  id: string
  version: number
  name: string
  settings: BehaviorSettings
  quiet_hours: QuietHours
  cooldown_seconds: number
  max_proactive_per_day: number
  active: boolean
  created_at: string
}

export interface BehaviorState {
  last_interaction_at?: string
  last_conversation_id?: string
  last_proactive_at?: string
  proactive_count: number
  proactive_date: string
  trigger_stats: Record<string, number>
  updated_at: string
}

export interface TriggerEvent {
  id: string
  trigger_type: string
  status: string
  reason: string
  scheduled_for?: string
  delivered_at?: string
  conversation_id?: string
  payload: Record<string, unknown>
  created_at: string
  updated_at: string
}

export interface Continuity {
  last_interaction_at?: string
  last_conversation_id?: string
  is_returning: boolean
  hours_since_last_interaction?: number
}

export interface BehaviorResponse {
  profile: BehaviorProfile
  profiles: BehaviorProfile[]
  state: BehaviorState
  continuity: Continuity
  triggers: TriggerEvent[]
}

export interface EvaluateResult {
  allowed: boolean
  status: string
  reason: string
  profile_version: number
  trigger?: TriggerEvent
  evaluated_at: string
}

export interface ProviderConfig {
  id?: string
  name: string
  kind: 'echo' | 'openai_compatible'
  base_url?: string
  api_key_env?: string
  models: string[]
  enabled: boolean
  priority: number
  created_at?: string
  updated_at?: string
}

export interface ProvidersResponse {
  providers: ProviderConfig[]
  routing: { provider: string; model: string }[]
  runtime_health: string
}

export interface AITask {
  id: string
  conversation_id?: string
  kind: string
  status: string
  provider: string
  model: string
  error?: string
  attempts: number
  max_attempts: number
  latency_ms?: number
  created_at: string
  started_at?: string
  completed_at?: string
  updated_at: string
}

export interface Task {
  id: string
  type: string
  status: string
  payload: Record<string, unknown>
  result: Record<string, unknown>
  attempts: number
  max_attempts: number
  run_at: string
  started_at?: string
  finished_at?: string
  error?: string
  cancel_requested: boolean
  created_by: string
  created_at: string
  updated_at: string
}

export interface TaskEvent {
  id: string
  task_id: string
  event_type: string
  detail: Record<string, unknown>
  created_at: string
}

export interface TaskDetail {
  task: Task
  events: TaskEvent[]
}

export interface SystemStatus {
  service: string
  version: string
  database: string
  ai_runtime: string
  providers: number
  task_worker: boolean
  tasks: Record<string, number>
  active_memories: number
  time: string
}

export interface AuditEvent {
  id: number
  actor: string
  action: string
  resource_type: string
  resource_id: string
  metadata: Record<string, unknown>
  created_at: string
}
