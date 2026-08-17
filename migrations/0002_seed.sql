-- 0002_seed.sql: Idempotent seed data. Does NOT overwrite existing rows.
-- Re-running this file is safe and will be a no-op once seeded.

INSERT INTO users (id, username, email, role, status)
VALUES
    ('user-admin',    'alice.admin',    'alice@pattern.local',  'admin',    'active'),
    ('user-reviewer', 'bob.reviewer',   'bob@pattern.local',    'reviewer', 'active'),
    ('user-designer', 'carol.designer', 'carol@pattern.local',  'designer', 'active'),
    ('user-visitor',  'dave.visitor',   'dave@pattern.local',   'visitor',  'active')
ON CONFLICT (id) DO NOTHING;

INSERT INTO sources (id, title, author_name, license_url, collection_time, commercial_use, editorial_use, internal_use, expires_at, status, notes, region)
VALUES
    ('src-cloud-mountain', '云山纹样采集', '李纹样', 'https://example.local/license/cloud', '2025-09-01T00:00:00Z', TRUE, TRUE, TRUE, '2027-12-31T23:59:59Z', 'confirmed', '来源于本地非遗博物馆授权', 'CN-SW'),
    ('src-river-flow',     '江流纹样采集', '李纹样', 'https://example.local/license/river', '2025-10-12T00:00:00Z', FALSE, TRUE, TRUE, NULL, 'confirmed', '内部使用授权', 'CN-SE'),
    ('src-unknown-trial',  '待确认来源',   '匿名',   NULL,                                   '2025-11-01T00:00:00Z', FALSE, FALSE, FALSE, NULL, 'unconfirmed', '尚未签署协议', '')
ON CONFLICT (id) DO NOTHING;

INSERT INTO assets (id, source_id, title, sha256, mime_type, size_bytes, original_key, dominant_colors, status)
VALUES
    ('asset-cloud-001', 'src-cloud-mountain', '云山主纹样', '7b1d2f3e9a4b5c6d7e8f9a0b1c2d3e4f5a6b7c8d9e0f1a2b3c4d5e6f7a8b9c0d', 'image/png', 102400, 'cloud/001.png', ARRAY['#2F4F6F','#B0C4DE'], 'active'),
    ('asset-cloud-002', 'src-cloud-mountain', '云山辅纹样', '8c2d3f4e0a5b6c7d8e9f0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d', 'image/png', 98000,  'cloud/002.png', ARRAY['#1A2B3C','#3F5C7A'], 'active'),
    ('asset-river-001', 'src-river-flow',     '江流主纹样', '9d3e4f5a1b6c7d8e9f0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e', 'image/jpeg', 88000, 'river/001.jpg', ARRAY['#1B4F72','#5DADE2'], 'active'),
    ('asset-draft-001', 'src-unknown-trial',  '待入库草稿', '0e4f5a2b7c8d9e0f1a2b3c4d5e6f7a8b9c0d1e2f3a4b5c6d7e8f9a0b1c2d3e4f', 'image/webp', 76000, 'draft/001.webp', ARRAY['#000000','#FFFFFF'], 'draft')
ON CONFLICT (id) DO NOTHING;

INSERT INTO color_cards (id, name, code, hex_value, rgb_value, crafts, status, version)
VALUES
    ('color-azure', '云青', 'CA-001', '#2F4F6F', '47,79,111', ARRAY['weaving','printing'], 'active', 1),
    ('color-mist',  '雾白', 'CA-002', '#B0C4DE', '176,196,222', ARRAY['printing','dyeing'], 'active', 1),
    ('color-ink',   '墨黑', 'CA-003', '#1A2B3C', '26,43,60', ARRAY['weaving','knitting'], 'active', 1),
    ('color-river', '江蓝', 'CA-004', '#1B4F72', '27,79,114', ARRAY['dyeing','printing'], 'active', 1),
    ('color-azure-v2', '云青-修订', 'CA-005', '#2A4A6A', '42,74,106', ARRAY['embroidery'], 'active', 2)
ON CONFLICT (id) DO NOTHING;

INSERT INTO schemes (id, name, description, status, favorite)
VALUES
    ('scheme-spring-2026', '春日山水-2026', '春季新品云山主方案', 'approved', FALSE),
    ('scheme-river-summer', '夏日江流-2026', '夏季新品江流方案', 'submitted', TRUE),
    ('scheme-draft-autumn', '秋日草稿', '尚未提交的草稿方案', 'draft', FALSE)
ON CONFLICT (id) DO NOTHING;

INSERT INTO scheme_assets (scheme_id, asset_id, display_order)
VALUES
    ('scheme-spring-2026', 'asset-cloud-001', 0),
    ('scheme-spring-2026', 'asset-cloud-002', 1),
    ('scheme-river-summer','asset-river-001', 0)
ON CONFLICT DO NOTHING;

INSERT INTO scheme_palette (scheme_id, color_card_id)
VALUES
    ('scheme-spring-2026','color-azure'),
    ('scheme-spring-2026','color-mist'),
    ('scheme-river-summer','color-river')
ON CONFLICT DO NOTHING;
