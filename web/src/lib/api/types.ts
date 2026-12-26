export type TicketState =
  | "queued"
  | "reserved"
  | "running"
  | "reported"
  | "closed"
  | "blocked"
  | "uncertain"
  | "failed"
  | "dropped"
  | "stale";

export type TicketActivity = {
  state: string;
  source?: string;
  heuristic: boolean;
  since?: string;
  tool?: string;
};

export type AgentSession = {
  provider: string;
  folder?: string;
  state: "working" | "idle" | "waiting_input" | "unknown";
  tool?: string;
  since?: string;
};

export type TicketScope = "read-only" | "unbounded" | string[];

export type Ticket = {
  id: string;
  name: string;
  role: string;
  state: TicketState;
  reason: string;
  owner: string;
  provider: string;
  profile: string;
  scope: TicketScope;
  deps: string[];
  generation: number;
  attempt: string;
  review?: string;
  goal?: string;
  held?: boolean;
  position?: number;
  priority?: string;
  tokens?: number;
  cost?: number | null;
  activity?: TicketActivity;
  started_at?: string;
  ended_at?: string;
};

export type TerminalSession = {
  locator: string;
  attempt: string;
  alive: boolean;
};

export type QuotaRow = {
  provider: string;
  pool: string;
  percent: number;
  recorded_at: string;
  expires_at: string;
  ceiling_pct?: number;
};

export type StateCounts = Record<string, number>;

export type StateSummary = {
  running: number;
  waitingOnYou: number;
  queued: number;
  blocked: number;
};

export type AdvisorSnapshot = {
  state: string;
};

export type State = {
  queuePaused?: boolean;
  schema: number;
  ruleset_generation: string;
  host: string;
  degraded: string;
  tickets: Ticket[];
  counts: StateCounts;
  quota: QuotaRow[];
  running_agents: number;
  agents?: AgentSession[];
  unreadTickets?: number;
  terminals: TerminalSession[];
  advisor: AdvisorSnapshot;
  summary: StateSummary;
  power?: PowerStatus;
};

export type PowerStatus = {
  on_battery: boolean;
  warn: boolean;
  keep_awake: string;
  detail: string;
};

export type GraphNode = {
  id: string;
  name: string;
  role: string;
  state: string;
  provider?: string;
  layer: number;
  blocked?: boolean;
  elapsed_ns?: number;
  deps?: string[];
  dependents?: string[];
};

export type GraphEdge = {
  from: string;
  to: string;
  broken?: boolean;
};

export type Graph = {
  nodes: GraphNode[];
  edges: GraphEdge[];
  layers: string[][];
};

export type WatchEventKind =
  | "state"
  | "activity"
  | "new"
  | "stalled"
  | "done"
  | "quota";

export type WatchEvent = {
  time: string;
  ticket: string;
  name: string;
  kind: WatchEventKind;
  from: string;
  to: string;
};

export type ConnectionStatus =
  | { kind: "live" }
  | { kind: "reconnecting"; nextRetryAt: number }
  | { kind: "offline" };

export type ParseBatch<T> = {
  items: T[];
  dropped: number;
};