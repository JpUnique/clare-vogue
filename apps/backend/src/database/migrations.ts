import { promises as fs } from 'fs';
import path from 'path';
import { fileURLToPath } from 'url';
import { dirname } from 'path';
import { Pool } from 'pg';

interface MigrationRecord {
  id: string;
  name: string;
  executed_at: Date;
}

export class MigrationRunner {
  private pool: Pool;
  private migrationsDir: string;

  constructor(pool: Pool) {
    this.pool = pool;
    const __dirname = dirname(fileURLToPath(import.meta.url));
    this.migrationsDir = path.join(__dirname, '../../migration');
  }

  async initialize(): Promise<void> {
    // Create migrations tracking table if it doesn't exist
    await this.pool.query(`
      CREATE TABLE IF NOT EXISTS "__drizzle_migrations" (
        id SERIAL PRIMARY KEY,
        name VARCHAR(255) NOT NULL UNIQUE,
        executed_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
      );
    `);
  }

  async getExecutedMigrations(): Promise<Set<string>> {
    try {
      const result = await this.pool.query(
        'SELECT name FROM "__drizzle_migrations" ORDER BY executed_at'
      );
      return new Set(result.rows.map((row) => row.name));
    } catch {
      return new Set();
    }
  }

  async getMigrationFiles(): Promise<string[]> {
    try {
      const files = await fs.readdir(this.migrationsDir);
      return files
        .filter((f) => f.endsWith('.sql'))
        .sort(); // Sort alphabetically to ensure order
    } catch {
      console.warn(`Migrations directory not found: ${this.migrationsDir}`);
      return [];
    }
  }

  async runMigrations(): Promise<void> {
    console.log('[Migrations] Starting database migrations...');

    try {
      await this.initialize();
      const executedMigrations = await this.getExecutedMigrations();
      const migrationFiles = await this.getMigrationFiles();

      console.log(`[Migrations] Found ${migrationFiles.length} migration files, ${executedMigrations.size} already executed`);

      if (migrationFiles.length === 0) {
        console.log('[Migrations] No migration files found');
        return;
      }

      const pendingMigrations = migrationFiles.filter(
        (f) => !executedMigrations.has(f)
      );

      if (pendingMigrations.length === 0) {
        console.log('[Migrations] ✓ All migrations already executed');
        return;
      }

      console.log(`[Migrations] Found ${pendingMigrations.length} pending migrations: ${pendingMigrations.join(', ')}`);

      for (const file of pendingMigrations) {
        console.log(`[Migrations] Executing: ${file}`);
        await this.executeMigration(file);
        console.log(`[Migrations] ✓ Completed: ${file}`);
      }

      console.log('[Migrations] ✓ All migrations completed successfully');
    } catch (error) {
      console.error('[Migrations] ✗ Migration failed:', error);
      throw error;
    }

    console.log('✓ All migrations completed successfully');
  }

  private async executeMigration(filename: string): Promise<void> {
    const filepath = path.join(this.migrationsDir, filename);

    try {
      const sql = await fs.readFile(filepath, 'utf-8');

      // Split by statement-breakpoint comments used by Drizzle
      const statements = sql
        .split('--> statement-breakpoint')
        .map((s) => s.trim())
        .filter((s) => s.length > 0);

      console.log(`Executing migration: ${filename}`);

      for (const statement of statements) {
        if (statement.trim()) {
          await this.pool.query(statement);
        }
      }

      // Record migration as executed
      await this.pool.query(
        'INSERT INTO "__drizzle_migrations" (name) VALUES ($1)',
        [filename]
      );

      console.log(`✓ ${filename}`);
    } catch (error) {
      console.error(`✗ Migration failed: ${filename}`);
      throw error;
    }
  }
}
