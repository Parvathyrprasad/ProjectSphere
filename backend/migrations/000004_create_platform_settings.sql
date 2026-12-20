-- Migration: 000004_create_platform_settings
-- Purpose: Store persistent platform-wide configuration.

CREATE TABLE platform_settings (
    id SMALLINT PRIMARY KEY DEFAULT 1
        CHECK (id = 1),

    platform_name VARCHAR(120) NOT NULL
        DEFAULT 'ProjectSphere',

    support_email VARCHAR(255) NOT NULL
        DEFAULT '',

    default_timezone VARCHAR(100) NOT NULL
        DEFAULT 'UTC',

    maintenance_mode BOOLEAN NOT NULL
        DEFAULT FALSE,

    allow_new_organizations BOOLEAN NOT NULL
        DEFAULT TRUE,

    updated_by UUID
        REFERENCES users(id)
        ON DELETE SET NULL,

    updated_at TIMESTAMPTZ NOT NULL
        DEFAULT NOW()
);

-- Keep exactly one platform settings record.
INSERT INTO platform_settings (id)
VALUES (1)
ON CONFLICT (id) DO NOTHING;