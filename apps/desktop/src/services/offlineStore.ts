import initSqlJs from "sql.js";
import wasmUrl from "sql.js/dist/sql-wasm.wasm?url";

import type { LocalStudent, OutboxEvent, SyncChangeItem, SyncCheckpoint, SyncConflict, SyncPullResult } from "../domain/offline";

const SQLITE_BLOB_KEY = "desktop.phase2.sqlite";

type SQLiteDatabase = initSqlJs.Database;

let dbPromise: Promise<SQLiteDatabase> | null = null;
let sqlPromise: ReturnType<typeof initSqlJs> | null = null;

function getSQL(): ReturnType<typeof initSqlJs> {
  if (!sqlPromise) {
    sqlPromise = initSqlJs({ locateFile: () => wasmUrl });
  }
  return sqlPromise;
}

function nowIso(): string {
  return new Date().toISOString();
}

function createId(): string {
  if (typeof crypto !== "undefined" && typeof crypto.randomUUID === "function") {
    return crypto.randomUUID();
  }
  return `${Date.now()}-${Math.random().toString(16).slice(2)}`;
}

function loadPersistedDatabase(): Uint8Array | null {
  if (typeof localStorage === "undefined") {
    return null;
  }

  const raw = localStorage.getItem(SQLITE_BLOB_KEY);
  if (!raw) {
    return null;
  }

  try {
    const parsed: unknown = JSON.parse(raw);
    if (!Array.isArray(parsed) || parsed.length === 0 ||
        !parsed.every((value: unknown) => typeof value === "number" && Number.isInteger(value) && value >= 0 && value <= 255)) {
      throw new Error("Invalid database bytes");
    }
    return new Uint8Array(parsed);
  } catch {
    throw new Error("The saved local database is invalid and cannot be loaded.");
  }
}

function persistDatabase(db: SQLiteDatabase): void {
  if (typeof localStorage === "undefined") {
    return;
  }

  const bytes = Array.from(db.export());
  localStorage.setItem(SQLITE_BLOB_KEY, JSON.stringify(bytes));
}

async function getDatabase(): Promise<SQLiteDatabase> {
  if (!dbPromise) {
    dbPromise = (async () => {
      const SQL = await getSQL();

      const persisted = loadPersistedDatabase();
      const db = persisted ? new SQL.Database(persisted) : new SQL.Database();

      db.run(`
        CREATE TABLE IF NOT EXISTS local_students (
          id TEXT PRIMARY KEY,
          admission_no TEXT NOT NULL,
          full_name TEXT NOT NULL,
          grade_section TEXT NOT NULL,
          created_at TEXT NOT NULL,
          updated_at TEXT NOT NULL
        );

        CREATE TABLE IF NOT EXISTS outbox_events (
          event_id TEXT PRIMARY KEY,
          entity_type TEXT NOT NULL,
          entity_id TEXT NOT NULL,
          operation TEXT NOT NULL,
          base_version INTEGER NOT NULL,
          new_version INTEGER NOT NULL,
          payload TEXT NOT NULL,
          created_at TEXT NOT NULL,
          attempts INTEGER NOT NULL,
          status TEXT NOT NULL,
          last_error TEXT NOT NULL,
          synced_at TEXT
        );

        CREATE TABLE IF NOT EXISTS sync_checkpoints (
          stream TEXT PRIMARY KEY,
          cursor TEXT NOT NULL,
          updated_at TEXT NOT NULL
        );

        CREATE TABLE IF NOT EXISTS sync_inbox (
          stream TEXT NOT NULL,
          event_id TEXT NOT NULL,
          entity_type TEXT NOT NULL,
          entity_id TEXT NOT NULL,
          operation TEXT NOT NULL,
          payload TEXT NOT NULL,
          created_at TEXT NOT NULL,
          PRIMARY KEY (stream, event_id)
        );

        CREATE TABLE IF NOT EXISTS sync_conflicts (
          conflict_id TEXT PRIMARY KEY,
          entity_type TEXT NOT NULL,
          entity_id TEXT NOT NULL,
          local_payload TEXT NOT NULL,
          server_payload TEXT NOT NULL,
          reason TEXT NOT NULL,
          created_at TEXT NOT NULL,
          resolved_at TEXT,
          resolution TEXT NOT NULL DEFAULT ''
        );
      `);

      persistDatabase(db);
      return db;
    })();
  }

  return dbPromise;
}

function queryRows<T>(
  db: SQLiteDatabase,
  sql: string,
  mapper: (record: Record<string, initSqlJs.SqlValue>) => T,
): T[] {
  const result = db.exec(sql);
  if (result.length === 0) {
    return [];
  }

  const { columns, values } = result[0];
  return values.map((row) => {
    const record: Record<string, initSqlJs.SqlValue> = {};
    for (let i = 0; i < columns.length; i += 1) {
      record[columns[i]] = row[i];
    }
    return mapper(record);
  });
}

export async function initializeOfflineStore(): Promise<void> {
  await getDatabase();
}

export async function listStudents(): Promise<LocalStudent[]> {
  const db = await getDatabase();
  return queryRows(db, "SELECT id, admission_no, full_name, grade_section, created_at, updated_at FROM local_students ORDER BY created_at DESC", (row) => ({
    id: String(row.id),
    admission_no: String(row.admission_no),
    full_name: String(row.full_name),
    grade_section: String(row.grade_section),
    created_at: String(row.created_at),
    updated_at: String(row.updated_at),
  }));
}

export async function listOutboxEvents(): Promise<OutboxEvent[]> {
  const db = await getDatabase();
  return queryRows(
    db,
    "SELECT event_id, entity_type, entity_id, operation, base_version, new_version, payload, created_at, attempts, status, last_error, synced_at FROM outbox_events ORDER BY created_at DESC",
    (row) => ({
      event_id: String(row.event_id),
      entity_type: String(row.entity_type),
      entity_id: String(row.entity_id),
      operation: row.operation as "create" | "update" | "delete",
      base_version: Number(row.base_version),
      new_version: Number(row.new_version),
      payload: JSON.parse(String(row.payload)) as Record<string, unknown>,
      created_at: String(row.created_at),
      attempts: Number(row.attempts),
      status: row.status as OutboxEvent["status"],
      last_error: String(row.last_error),
      synced_at: row.synced_at ? String(row.synced_at) : null,
    }),
  );
}

export async function listCheckpoints(): Promise<SyncCheckpoint[]> {
  const db = await getDatabase();
  return queryRows(db, "SELECT stream, cursor, updated_at FROM sync_checkpoints ORDER BY stream ASC", (row) => ({
    stream: String(row.stream),
    cursor: String(row.cursor),
    updated_at: String(row.updated_at),
  }));
}

export async function listConflicts(): Promise<SyncConflict[]> {
  const db = await getDatabase();
  return queryRows(
    db,
    "SELECT conflict_id, entity_type, entity_id, local_payload, server_payload, reason, created_at, resolved_at, resolution FROM sync_conflicts ORDER BY created_at DESC",
    (row) => ({
      conflict_id: String(row.conflict_id),
      entity_type: String(row.entity_type),
      entity_id: String(row.entity_id),
      local_payload: JSON.parse(String(row.local_payload)) as Record<string, unknown>,
      server_payload: JSON.parse(String(row.server_payload)) as Record<string, unknown>,
      reason: String(row.reason),
      created_at: String(row.created_at),
      resolved_at: row.resolved_at ? String(row.resolved_at) : null,
      resolution: String(row.resolution ?? ""),
    }),
  );
}

export async function createStudent(input: {
  admission_no: string;
  full_name: string;
  grade_section: string;
}): Promise<LocalStudent> {
  const db = await getDatabase();
  const ts = nowIso();
  const student: LocalStudent = {
    id: createId(),
    admission_no: input.admission_no,
    full_name: input.full_name,
    grade_section: input.grade_section,
    created_at: ts,
    updated_at: ts,
  };

  db.run(
    "INSERT INTO local_students (id, admission_no, full_name, grade_section, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)",
    [student.id, student.admission_no, student.full_name, student.grade_section, student.created_at, student.updated_at],
  );
  persistDatabase(db);

  await enqueueOutboxEvent({
    entity_type: "student",
    entity_id: student.id,
    operation: "create",
    payload: { ...student },
  });

  return student;
}

export async function enqueueOutboxEvent(input: {
  entity_type: string;
  entity_id: string;
  operation: "create" | "update" | "delete";
  payload: Record<string, unknown>;
}): Promise<OutboxEvent> {
  const db = await getDatabase();
  const event: OutboxEvent = {
    event_id: createId(),
    entity_type: input.entity_type,
    entity_id: input.entity_id,
    operation: input.operation,
    base_version: 0,
    new_version: 1,
    payload: input.payload,
    created_at: nowIso(),
    attempts: 0,
    status: "pending",
    last_error: "",
    synced_at: null,
  };

  db.run(
    "INSERT INTO outbox_events (event_id, entity_type, entity_id, operation, base_version, new_version, payload, created_at, attempts, status, last_error, synced_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
    [
      event.event_id,
      event.entity_type,
      event.entity_id,
      event.operation,
      event.base_version,
      event.new_version,
      JSON.stringify(event.payload),
      event.created_at,
      event.attempts,
      event.status,
      event.last_error,
      event.synced_at,
    ],
  );

  persistDatabase(db);
  return event;
}

export async function savePulledChanges(result: SyncPullResult): Promise<void> {
  if (typeof localStorage === "undefined") {
    throw new Error("Local storage is unavailable; pulled changes cannot be saved.");
  }
  if (!result.stream || typeof result.cursor !== "string" || !Array.isArray(result.changes)) {
    throw new Error("Invalid sync pull response.");
  }

  const db = await getDatabase();
  for (const change of result.changes) {
    if (change.stream !== result.stream || !change.event_id || !change.entity_type || !change.entity_id ||
        !change.operation || !change.created_at || !change.payload || typeof change.payload !== "object" ||
        Array.isArray(change.payload)) {
      throw new Error("Invalid sync change.");
    }
    db.run(
      `INSERT INTO sync_inbox (stream, event_id, entity_type, entity_id, operation, payload, created_at)
       VALUES (?, ?, ?, ?, ?, ?, ?)
       ON CONFLICT(stream, event_id) DO NOTHING`,
      [change.stream, change.event_id, change.entity_type, change.entity_id, change.operation,
        JSON.stringify(change.payload), change.created_at],
    );
  }
  persistDatabase(db);

  const escapedStream = result.stream.split("'").join("''");
  const previous = queryRows(
    db,
    `SELECT cursor, updated_at FROM sync_checkpoints WHERE stream = '${escapedStream}' LIMIT 1`,
    (row) => ({ cursor: String(row.cursor), updated_at: String(row.updated_at) }),
  )[0];
  try {
    db.run(
      `
      INSERT INTO sync_checkpoints (stream, cursor, updated_at)
      VALUES (?, ?, ?)
      ON CONFLICT(stream) DO UPDATE SET
        cursor = excluded.cursor,
        updated_at = excluded.updated_at
      `,
      [result.stream, result.cursor, nowIso()],
    );
    persistDatabase(db);
  } catch (error) {
    if (previous) {
      db.run("UPDATE sync_checkpoints SET cursor = ?, updated_at = ? WHERE stream = ?",
        [previous.cursor, previous.updated_at, result.stream]);
    } else {
      db.run("DELETE FROM sync_checkpoints WHERE stream = ?", [result.stream]);
    }
    throw error;
  }
}

export async function listPulledChanges(): Promise<SyncChangeItem[]> {
  const db = await getDatabase();
  return queryRows(db, "SELECT stream, event_id, entity_type, entity_id, operation, payload, created_at FROM sync_inbox ORDER BY created_at, event_id", (row) => ({
    stream: String(row.stream),
    event_id: String(row.event_id),
    entity_type: String(row.entity_type),
    entity_id: String(row.entity_id),
    operation: String(row.operation),
    payload: JSON.parse(String(row.payload)) as Record<string, unknown>,
    created_at: String(row.created_at),
  }));
}

export async function getCheckpointCursor(stream: string): Promise<string> {
  const db = await getDatabase();
  const escapedStream = stream.split("'").join("''");
  const rows = queryRows(db, `SELECT cursor FROM sync_checkpoints WHERE stream = '${escapedStream}' LIMIT 1`, (row) => ({
    cursor: String(row.cursor),
  }));
  return rows[0]?.cursor ?? "";
}

export async function updateOutboxEvents(events: OutboxEvent[]): Promise<void> {
  const db = await getDatabase();
  for (const event of events) {
    db.run(
      "UPDATE outbox_events SET attempts = ?, status = ?, last_error = ?, synced_at = ? WHERE event_id = ?",
      [event.attempts, event.status, event.last_error, event.synced_at, event.event_id],
    );
  }
  persistDatabase(db);
}

export async function upsertConflicts(conflicts: SyncConflict[]): Promise<void> {
  const db = await getDatabase();
  for (const conflict of conflicts) {
    db.run(
      `
        INSERT INTO sync_conflicts
        (conflict_id, entity_type, entity_id, local_payload, server_payload, reason, created_at, resolved_at, resolution)
        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
        ON CONFLICT(conflict_id) DO UPDATE SET
          local_payload = excluded.local_payload,
          server_payload = excluded.server_payload,
          reason = excluded.reason,
          resolved_at = excluded.resolved_at,
          resolution = excluded.resolution
      `,
      [
        conflict.conflict_id,
        conflict.entity_type,
        conflict.entity_id,
        JSON.stringify(conflict.local_payload),
        JSON.stringify(conflict.server_payload),
        conflict.reason,
        conflict.created_at,
        conflict.resolved_at,
        conflict.resolution,
      ],
    );
  }
  persistDatabase(db);
}

export async function markConflictResolved(conflictID: string, resolution: string): Promise<void> {
  const db = await getDatabase();
  db.run("UPDATE sync_conflicts SET resolved_at = ?, resolution = ? WHERE conflict_id = ?", [nowIso(), resolution, conflictID]);
  persistDatabase(db);
}

export async function clearOfflineStore(): Promise<void> {
  const db = await getDatabase();
  db.run("DELETE FROM local_students");
  db.run("DELETE FROM outbox_events");
  db.run("DELETE FROM sync_checkpoints");
  db.run("DELETE FROM sync_inbox");
  db.run("DELETE FROM sync_conflicts");
  persistDatabase(db);
}
