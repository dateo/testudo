// Testudo console components: the public API, as documentation.
// Composition over configuration: regions are sub-components, modes are explicit variants.

type Verdict = "allow" | "block" | "reject" | "inspect";
type ObjectState = "applied" | "pending" | "applying" | "failed" | "disabled";
type Density = "comfortable" | "compact";
type Node = HTMLElement | string;

interface StoreMeta { loading: boolean; error?: string; updatedAt?: Date; stale: boolean; }
/** Every data area exposes one store; components never call the API directly. */
interface Store<S, A> { state: S; actions: A; meta: StoreMeta; subscribe(fn: () => void): () => void; }

export interface ButtonProps { label: string; variant?: "primary" | "default" | "ghost" | "danger" | "danger-outline"; size?: "md" | "sm"; icon?: string; busyLabel?: string; disabledReason?: string; }
export interface StatusBadgeProps { state?: ObjectState | "default" | "generated"; verdict?: Verdict; }
export interface ObjectPillProps { kind: string; name: string; href: string; detail?: string; negated?: boolean; removable?: boolean; }

/** One searchable field for every reference. */
export interface ObjectPickerProps {
  field: string;                       // "filter_rule.source": the schema decides the sources
  sources: Array<"host" | "host_group" | "network" | "zone" | "interface" | "identity" | "dynamic_list" | "device" | "service" | "service_group">;
  literals?: Array<"ip" | "cidr" | "range" | "fqdn" | "port">;
  multiple?: boolean; negatable?: boolean;
  value: Array<{ ref?: string; literal?: string; negate?: boolean }>;
  onChange(value: ObjectPickerProps["value"]): void;
}

/** Compound: DataTable.Toolbar, .BulkBar, .Table, .Footer. */
export interface DataTableProps<Row> { store: Store<{ rows: Row[]; total: number }, { sort(col: string): void; filter(q: string): void }>; columns: Array<{ key: string; label: string; numeric?: boolean }>; rowHref(row: Row): string; density?: Density; live?: boolean; }

/** Explicit variants instead of modes: ViewSheet, EditSheet, WizardSheet.
 *  Compound regions: SideSheet.Nav, .Header, .Tabs, .Body, .Footer. */
export interface SideSheetFrameProps { label: string; kind: string; position?: { index: number; total: number }; onStep?(delta: 1 | -1): void; onClose(): void; }
export interface ViewSheetProps extends SideSheetFrameProps { facts: Node[]; actions: ButtonProps[]; overflow: ButtonProps[]; tabs: Array<"overview" | "references" | "activity" | "history" | string>; }
export interface EditSheetProps extends SideSheetFrameProps { dirtyCount(): number; onSave(): Promise<void>; onCancel(): void; }
export interface WizardSheetProps extends SideSheetFrameProps { steps: string[]; current: number; onBack(): void; onNext(): Promise<void>; finishLabel: string; }

export interface KpiTileProps { label: string; icon: string; value: string; unit?: string; baseline?: string; limit?: { used: number; max: number }; href?: string; }
export interface ChartPanelProps { title: string; unit: string; range: string; span: 3 | 4 | 6 | 8 | 12; height: "chart" | "tall"; store: Store<unknown, unknown>; emptyAction?: ButtonProps; }
export interface EmptyStateProps { variant: "first-use" | "nothing-yet" | "not-enabled" | "filtered" | "no-permission" | "error"; title: string; text: string; actions?: ButtonProps[]; }
export interface BannerProps { tone: "info" | "warning" | "danger"; title: string; text: string; actions?: ButtonProps[]; }
export interface TopologyViewProps { view: "zone" | "interface" | "sites"; overlay: "throughput" | "sessions" | "loss" | "blocks"; store: Store<unknown, unknown>; onSelect(id: string): void; }

/** OverviewPage: one template for every overview, rendered from its
 *  definition (internal/overview/defs/<area>.json) and one answer
 *  (GET /api/v1/overviews/<area>?scope=&range=). Exactly four KPIs, at
 *  most two panel rows whose spans add up to 12; quiet rows replace the
 *  rows when the attention line is empty. */
export interface OverviewDefinition {
  area: string; title: string; group: string; question: string; href: string;
  action?: { label: string; href: string };
  attention: string[]; normal: string;
  kpis: [OverviewKpi, OverviewKpi, OverviewKpi, OverviewKpi];
  rows: OverviewPanel[][]; quiet?: OverviewPanel[][];
}
export interface OverviewKpi { id: string; label: string; icon: string; source: string; href: string; }
export interface OverviewPanel {
  id: string; kind: "timeseries" | "bars" | "table" | "list" | "matrix" | "sankey" | "map" | "grid" | "tabs" | "status" | "sites";
  title: string; unit?: string; source: string; span: 3 | 4 | 6 | 8 | 12; height?: "chart" | "tall"; href?: string;
}
export interface OverviewPageProps { area: string; scope?: string; range: "1h" | "24h" | "7d" | "custom"; from?: number; to?: number; }

/** Network device components (docs/design/network-devices,
 *  NetDevice-Components). */
export type PortState = "up" | "no-link" | "disabled" | "errors";
export interface PortTileProps { number: string; state: PortState; vlan?: number; trunk?: boolean; poe?: boolean; lag?: boolean;
  uplink?: boolean; selected?: boolean; label: string; onSelect(): void; }
export interface FrontPanelProps { members: { label: string; ports: PortTileProps[]; uplinks: PortTileProps[] }[];
  colourBy: "status" | "vlan" | "poe" | "speed" | "traffic"; order: "entity" | "name" | "index"; }
export interface LinkBadgeProps { speedMbps?: number; duplex?: "full" | "half" | "unknown"; up: boolean; capableMbps?: number; }
export interface VlanChipProps { id: number; name?: string; }
export interface VlanCellProps { state: "untagged" | "tagged" | "missing" | "none"; vlan: number; port: string; onOpen(): void; }
export interface PoeMeterProps { usedW: number; budgetW: number; thresholdPct?: number; }
export interface DataSourceChipProps { method: "snmpv3" | "snmpv2c" | "lldp" | "arp" | "controller"; readAt?: string; stale?: boolean; }
export interface NeighbourRowProps { name: string; kind: string; model?: string; localPort: string; remotePort: string;
  down?: boolean; known: boolean; href?: string; }
export interface PathHopProps { name: string; kind: string; place?: string; in?: string; out?: string; carries?: string; speedMbps?: number; last?: boolean; }
export interface ConfigDiffRowProps { setting: string; before: string; after: string; at: string; effect?: string; }
export interface MismatchCalloutProps { title: string; testudo: string; other: string; consequence: string;
  actions: { label: string; kind: "testudo" | "copy" | "intended"; href?: string; command?: string }[]; tone: "warning" | "danger"; }

// ListInput (components/ListInput): typed list values as chips.
export type ListType = "port" | "port-range" | "address" | "domain" | "fqdn" | "email" | "asn" | "text" | "server" | "indicator";
export interface ListInputProps {
  type: ListType;
  /** The server's per-value rule (the validate tag after dive), e.g. "portrange". */
  rule?: string;
  value: string[];
  max?: number;
  maxLen?: number;
  label?: string;
  readOnly?: boolean;
  /** A name for a known value: the service of a port, the host of an address. */
  describe?(value: string): string | undefined;
  suggest?(typed: string): { value: string; label?: string; hint?: string }[];
  onChange?(): void;
}
export interface ListInputHandle { node: HTMLElement; get(): string[]; invalid(): string; markValue(index: number, message: string): void; }
/** OrderedList takes the same props; rows carry their rank (Primary, Second…). */
export type OrderedListProps = ListInputProps;
export interface KeyValueProps {
  value: Record<string, string>;
  keyLabel?: string;
  valueLabel?: string;
  addLabel?: string;
  keyRule?: RegExp;
  readOnly?: boolean;
  onChange?(): void;
}

/** The assistant's A2UI catalog (docs/decisions/0034-ai-assistant.md, AI4;
 *  components/Assistant): what the assistant may compose. Props are data
 *  only: no callbacks, no HTML, no styles. internal/a2ui generates the
 *  catalog from these interfaces. */
export interface AssistantSource { n: number; id: string; title: string; trust: "verified" | "not_reviewed"; stale?: boolean; }
/** A Markdown subset (paragraphs, lists, emphasis, code, links to console
 *  routes "#/…" and concepts "docs:<id>"); [n] marks a citation of sources[n-1]. */
export interface TextProps { text: string; sources?: AssistantSource[]; }
export interface StackProps { children: string[]; }
export interface SectionProps { title: string; children: string[]; }
/** A way to a console page: its title, the path to it (Area › Page ›
 *  Object › Tab) and the address it opens, a console route "#/…" with
 *  its query (q, open, view; src and dst for Diagnose). The server builds the address; the
 *  first of an answer is primary. */
export interface NavigateButtonProps { title: string; path: string[]; route: string; query?: string; primary?: boolean; }
/** One stage of a checked connection: what it is, whether it lets the
 *  connection through, and what was found. */
export interface DiagnoseStep { title: string; state: "pass" | "block" | "warn" | "info" | "unknown"; text: string; }
/** The verdict of a check of one connection (Diagnose or a policy
 *  lookup): pass or block, the stage that stops it, the deciding rule and
 *  the stages; the verdict uses the verdict tokens. */
export interface DiagnoseResultProps { verdict: "pass" | "block" | "unknown"; title: string; where?: string; rule?: string; steps: DiagnoseStep[]; }
/** A record a check returned: a logged packet, an anomaly, an object. */
export interface EvidenceItem { id: string; kind: "log" | "anomaly" | "object" | "diagnose" | "lookup"; title: string; detail?: string; time?: string; state?: string; }
/** The records an answer rests on, each from a check of this turn. */
export interface EvidenceListProps { items: EvidenceItem[]; }
/** One field of a proposed object and its new value. */
export interface ChangeField { field: string; value: string; }
/** One object a proposal creates, changes or deletes. */
export interface ChangeItem { op: "create" | "update" | "delete"; kind: string; name: string; fields: ChangeField[]; }
/** A proposal to review (components/Assistant: Proposals): the change as
 *  a sentence, its objects and fields, what it changes, and whether it
 *  validated and passed the dry run. "Add to my draft" is bound to hash;
 *  nothing changes until the person commits and confirms. */
export interface ChangeSetReviewProps { proposal: string; hash: string; title: string; sentence: string; items: ChangeItem[]; impact: string[]; checked: boolean; dryRun?: boolean; }
