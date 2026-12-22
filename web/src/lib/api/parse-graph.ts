import { asBoolean, asNumber, asString, asStringArray, isRecord } from "./guards";
import type { Graph, GraphEdge, GraphNode, ParseBatch } from "./types";

function parseNode(raw: unknown): GraphNode | null {
  if (!isRecord(raw)) {
    return null;
  }
  const id = asString(raw.id);
  const role = asString(raw.role);
  const state = asString(raw.state);
  const layer = asNumber(raw.layer);
  if (id === null || role === null || state === null || layer === null) {
    return null;
  }
  const name = asString(raw.name) ?? id;
  const provider = asString(raw.provider) ?? undefined;
  const blocked = asBoolean(raw.blocked) ?? undefined;
  const elapsed_ns = asNumber(raw.elapsed_ns) ?? undefined;
  const deps = asStringArray(raw.deps) ?? undefined;
  const dependents = asStringArray(raw.dependents) ?? undefined;
  return {
    id,
    name,
    role,
    state,
    provider,
    layer,
    blocked,
    elapsed_ns,
    deps,
    dependents,
  };
}

function parseEdge(raw: unknown): GraphEdge | null {
  if (!isRecord(raw)) {
    return null;
  }
  const from = asString(raw.from);
  const to = asString(raw.to);
  if (from === null || to === null) {
    return null;
  }
  const broken = asBoolean(raw.broken) ?? undefined;
  return { from, to, broken };
}

function parseLayers(raw: unknown): string[][] | null {
  if (raw === null) {
    return [];
  }
  if (!Array.isArray(raw)) {
    return null;
  }
  const out: string[][] = [];
  for (const layer of raw) {
    const ids = asStringArray(layer);
    if (ids === null) {
      return null;
    }
    out.push(ids);
  }
  return out;
}

function parseNodes(raw: unknown): ParseBatch<GraphNode> {
  if (!Array.isArray(raw)) {
    return { items: [], dropped: 0 };
  }
  const items: GraphNode[] = [];
  let dropped = 0;
  for (const row of raw) {
    const node = parseNode(row);
    if (node === null) {
      dropped += 1;
      continue;
    }
    items.push(node);
  }
  return { items, dropped };
}

function parseEdges(raw: unknown): ParseBatch<GraphEdge> {
  if (!Array.isArray(raw)) {
    return { items: [], dropped: 0 };
  }
  const items: GraphEdge[] = [];
  let dropped = 0;
  for (const row of raw) {
    const edge = parseEdge(row);
    if (edge === null) {
      dropped += 1;
      continue;
    }
    items.push(edge);
  }
  return { items, dropped };
}

export type GraphParseResult = {
  graph: Graph | null;
  droppedRecords: number;
};

export function parseGraph(raw: unknown): GraphParseResult {
  if (!isRecord(raw)) {
    return { graph: null, droppedRecords: 0 };
  }
  const nodes = parseNodes(raw.nodes);
  const edges = parseEdges(raw.edges);
  const layers = parseLayers(raw.layers);
  if (layers === null) {
    return { graph: null, droppedRecords: nodes.dropped + edges.dropped };
  }
  return {
    graph: {
      nodes: nodes.items,
      edges: edges.items,
      layers,
    },
    droppedRecords: nodes.dropped + edges.dropped,
  };
}