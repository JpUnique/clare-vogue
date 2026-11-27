import { promises as fs } from 'fs';
import path from 'path';
import { fileURLToPath } from 'url';
import { dirname } from 'path';
import { Pool } from 'pg';

export class MigrationRunner {
  private pool: Pool;
  private migrationsDir: string;

  constructor(pool: Pool) {
    this.pool = pool;
    const __dirname = dirname(fileURLToPath(import.meta.url));
    this.migrationsDir = path.join(__dirname, '../../migration');
  }

  async initialize(): Promise<void> {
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
      return files.filter((f) => f.endsWith('.sql')).sort();
    } catch {
      console.warn(`Migrations directory not found: ${this.migrationsDir}`);
      return [];
    }
  }

  async tableExists(tableName: string): Promise<boolean> {
    try {
      const result = await this.pool.query(
        `SELECT 1 FROM information_schema.tables WHERE table_name = $1`,
        [tableName]
      );
      return result.rows.length > 0;
    } catch {
      return false;
    }
  }

  async policyExists(policyName: string, tableName: string): Promise<boolean> {
    try {
      const result = await this.pool.query(
        `SELECT 1 FROM pg_policies WHERE policyname = $1 AND tablename = $2`,
        [policyName, tableName]
      );
      return result.rows.length > 0;
    } catch {
      return false;
    }
  }

  async runMigrations(): Promise<void> {
    console.log('[Migrations] Starting database migrations...');

    try {
      await this.initialize();
      const migrationFiles = await this.getMigrationFiles();

      console.log(`[Migrations] Found ${migrationFiles.length} migration files`);

      if (migrationFiles.length === 0) {
        console.log('[Migrations] No migration files found');
        return;
      }

      // Check if main tables exist
      const authTableExists = await this.tableExists('auth_account_profiles');
      const policyExists = await this.policyExists('auth_account_profiles_insert_allow', 'auth_account_profiles');
      
      if (authTableExists && policyExists) {
        console.log('[Migrations] ✓ All database setup complete');
        return;
      }

      if (!authTableExists) {
        console.log('[Migrations] Database tables missing - running all migrations...');
      } else if (!policyExists) {
        console.log('[Migrations] RLS policies missing - re-running migrations 0015...');
      }

      // Clear migration tracking to allow fresh run
      try {
        await this.pool.query('DELETE FROM "__drizzle_migrations"');
      } catch {
        // Table might not exist yet
      }

      for (const file of migrationFiles) {
        console.log(`[Migrations] Executing: ${file}`);
        await this.executeMigration(file);
      }

      console.log('[Migrations] ✓ All migrations completed successfully');
    } catch (error) {
      console.error('[Migrations] ✗ Migration failed:', error);
      throw error;
    }
  }

  private async executeMigration(fileName: string): Promise<void> {
    const filePath = path.join(this.migrationsDir, fileName);
    const sql = await fs.readFile(filePath, 'utf-8');

    const statements = sql
      .split('--> statement-breakpoint')
      .map((s) => s.trim())
      .filter((s) => s.length > 0);

    for (const statement of statements) {
      try {
        await this.pool.query(statement);
      } catch (error: any) {
        const msg = error.message || '';
        // Only ignore specific idempotent errors
        if (msg.includes('already exists') || msg.includes('duplicate key')) {
          console.log(`[Migrations]   (skipped: ${msg.split('\n')[0]})`);
        } else {
          console.error(`[Migrations] Error in ${fileName}: ${msg}`);
          throw error;
        }
      }
    }

    // Record migration
    try {
      await this.pool.query(
        'INSERT INTO "__drizzle_migrations" (name) VALUES ($1)',
        [fileName]
      );
    } catch {
      // Already recorded
    }
  }
}
