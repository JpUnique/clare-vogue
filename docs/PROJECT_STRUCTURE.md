# Clare's Vogue - Project Structure

## 📁 Clean, Organized Structure

```
clare-vogue/
├── docs/                           ✅ All documentation
│   ├── QUICK_START.md              - How to set up and run
│   ├── MIGRATION_SAFETY.md         - Migration system explained
│   ├── MIGRATION_SETUP.md          - Detailed migration info
│   ├── SETUP_COMPLETE.md           - Complete setup guide
│   ├── README.md                   - Main project readme
│   ├── DEPLOYMENT.md               - Deployment guide
│   ├── DEPLOYMENT_GUIDE.md         - Additional deployment info
│   ├── CURRENT_STATE.md            - Project state tracker
│   ├── architecture.md             - System architecture
│   ├── data-model.md               - Database schema
│   ├── workflows.md                - Team workflows
│   ├── requirements.md             - Project requirements
│   ├── roadmap.md                  - Feature roadmap
│   ├── security-and-privacy.md     - Security guidelines
│   ├── product-overview.md         - Product overview
│   └── deployment-and-ci-cd.md     - CI/CD pipeline
│
├── apps/
│   ├── backend/
│   │   ├── migration/              ✅ 15 SQL migration files
│   │   │   ├── 0000_needy_bloodaxe.sql
│   │   │   ├── 0001_cynical_rattler.sql
│   │   │   ├── ...
│   │   │   └── 0014_add_password_reset_tokens.sql
│   │   ├── src/
│   │   │   ├── database/
│   │   │   │   ├── migrations.ts   - Migration runner
│   │   │   │   ├── schema.ts       - Drizzle schema
│   │   │   │   └── database.service.ts
│   │   │   ├── auth/               - Authentication
│   │   │   ├── customers/          - Customer management
│   │   │   ├── orders/             - Order tracking
│   │   │   ├── media/              - Media handling
│   │   │   └── ...
│   │   ├── scripts/
│   │   │   └── setup-db.sh         - Database setup script
│   │   ├── .env                    - Backend configuration
│   │   ├── package.json
│   │   └── tsconfig.json
│   │
│   └── frontend/
│       ├── src/
│       │   ├── app/
│       │   │   ├── auth-screen.tsx - Signup/Login UI
│       │   │   ├── media-workspace.tsx
│       │   │   ├── layout.tsx
│       │   │   └── ...
│       │   └── ...
│       ├── .env.local              - Frontend env
│       ├── package.json
│       └── next.config.ts
│
└── docs/                           ✅ Project documentation
```

## 🚀 Key Files

### Configuration
- **Backend**: `apps/backend/.env` - Database & port config
- **Frontend**: `apps/frontend/.env.local` - Backend URL
- **Backend Port**: 5000 (configured in .env)
- **Frontend Port**: 5001 (configured in next.config)

### Database
- **Migration System**: `src/database/migrations.ts`
- **SQL Files**: `migration/` folder (15 files)
- **Tracking**: `__drizzle_migrations` table (auto-created)
- **Setup Script**: `scripts/setup-db.sh`

### Documentation
- **Quick Start**: `docs/QUICK_START.md` → Start here!
- **Migration Guide**: `docs/MIGRATION_SAFETY.md`
- **Setup Details**: `docs/SETUP_COMPLETE.md`
- **Full Info**: See `docs/` folder (16 files)

## ✅ What's Clean

✅ **No Drizzle Folder References**
- ✅ Removed `drizzle/` folder
- ✅ Removed `drizzle.backup/` folder
- ✅ Removed `drizzle.config.ts`
- ✅ Using `migration/` folder (clear naming)

✅ **All Documentation Centralized**
- ✅ All `.md` files in `/docs` folder
- ✅ 16 organized documentation files
- ✅ Easy to find and reference

✅ **Clear Folder Structure**
- ✅ `migration/` - SQL files (15 files)
- ✅ `docs/` - Documentation (16 files)
- ✅ No redundant folders
- ✅ Engineer-friendly naming

## 🔧 Getting Started

1. **Read**: `docs/QUICK_START.md`
2. **Setup Database**: Run PostgreSQL setup commands
3. **Start Backend**: `npm run start:dev` (auto-runs migrations)
4. **Open Frontend**: `http://localhost:5001`

## 📊 Project Stats

- **SQL Migration Files**: 15
- **Documentation Files**: 16
- **Backend Endpoints**: 30+
- **Tables Created**: 8+ (from migrations)
- **Database Tracking**: Built-in migration tracking

---

**Everything is clean, organized, and ready to use!** ✨
