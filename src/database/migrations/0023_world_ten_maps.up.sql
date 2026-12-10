-- Seed the remaining 9 level-gated world maps (Lv 2-10) and their 63 published
-- TOEIC Part 1-7 training zones. Night City (Lv 1) is preserved untouched.
INSERT INTO game_maps (id, slug, title, asset_key, status, required_level)
VALUES
    ('72000000-0000-4000-8000-000000000002', 'neon-docks', 'Neon Docks', 'neon-docks', 'published', 2),
    ('72000000-0000-4000-8000-000000000003', 'iron-foundry', 'Iron Foundry', 'iron-foundry', 'published', 3),
    ('72000000-0000-4000-8000-000000000004', 'subway-undercity', 'Subway Undercity', 'subway-undercity', 'published', 4),
    ('72000000-0000-4000-8000-000000000005', 'holo-bazaar', 'Holo Bazaar', 'holo-bazaar', 'published', 5),
    ('72000000-0000-4000-8000-000000000006', 'data-vaults', 'Data Vaults', 'data-vaults', 'published', 6),
    ('72000000-0000-4000-8000-000000000007', 'skyway-district', 'Skyway District', 'skyway-district', 'published', 7),
    ('72000000-0000-4000-8000-000000000008', 'corpo-spire', 'Corpo Spire', 'corpo-spire', 'published', 8),
    ('72000000-0000-4000-8000-000000000009', 'orbital-elevator', 'Orbital Elevator', 'orbital-elevator', 'published', 9),
    ('72000000-0000-4000-8000-000000000010', 'nexus-citadel', 'NEXUS Citadel', 'nexus-citadel', 'published', 10)
ON CONFLICT (slug) DO UPDATE SET
    title = EXCLUDED.title,
    asset_key = EXCLUDED.asset_key,
    required_level = EXCLUDED.required_level,
    status = 'published';

INSERT INTO map_locations (id, map_id, slug, title, kind, toeic_part, x, y, position, required_level, status)
SELECT data.id, map.id, data.slug, data.title, 'training', data.part, data.x, data.y,
    CASE WHEN EXISTS (SELECT 1 FROM map_locations existing WHERE existing.map_id = map.id AND existing.position = data.part)
         THEN greatest(7, (SELECT coalesce(max(position), 0) FROM map_locations WHERE map_id = map.id)) + data.part
         ELSE data.part END,
    1, 'published'
FROM game_maps map
CROSS JOIN (VALUES
    -- Lv 2: Neon Docks (Waterfront Piers)
    ('neon-docks', '72000000-0000-4000-8000-000000000021'::uuid, 'pier-watch', 'Pier Watch', 1, 2.0, 3.0),
    ('neon-docks', '72000000-0000-4000-8000-000000000022'::uuid, 'harbor-comms', 'Harbor Comms', 2, 7.0, 3.0),
    ('neon-docks', '72000000-0000-4000-8000-000000000023'::uuid, 'dockside-dispatch', 'Dockside Dispatch', 3, 13.0, 3.0),
    ('neon-docks', '72000000-0000-4000-8000-000000000024'::uuid, 'cargo-manifests', 'Cargo Manifests', 4, 19.0, 3.0),
    ('neon-docks', '72000000-0000-4000-8000-000000000025'::uuid, 'customs-desk', 'Customs Desk', 5, 4.0, 9.0),
    ('neon-docks', '72000000-0000-4000-8000-000000000026'::uuid, 'shipping-office', 'Shipping Office', 6, 11.0, 9.0),
    ('neon-docks', '72000000-0000-4000-8000-000000000027'::uuid, 'port-authority', 'Port Authority', 7, 18.0, 9.0),
    -- Lv 3: Iron Foundry (Industrial Yard)
    ('iron-foundry', '72000000-0000-4000-8000-000000000031'::uuid, 'slag-gate', 'Slag Gate', 1, 2.0, 2.0),
    ('iron-foundry', '72000000-0000-4000-8000-000000000032'::uuid, 'foundry-intercom', 'Foundry Intercom', 2, 8.0, 2.0),
    ('iron-foundry', '72000000-0000-4000-8000-000000000033'::uuid, 'crane-control', 'Crane Control', 3, 14.0, 2.0),
    ('iron-foundry', '72000000-0000-4000-8000-000000000034'::uuid, 'smelter-pa', 'Smelter PA', 4, 20.0, 2.0),
    ('iron-foundry', '72000000-0000-4000-8000-000000000035'::uuid, 'rivet-workshop', 'Rivet Workshop', 5, 3.0, 10.0),
    ('iron-foundry', '72000000-0000-4000-8000-000000000036'::uuid, 'blueprint-bay', 'Blueprint Bay', 6, 11.0, 10.0),
    ('iron-foundry', '72000000-0000-4000-8000-000000000037'::uuid, 'forge-ledger', 'Forge Ledger', 7, 19.0, 10.0),
    -- Lv 4: Subway Undercity (Metro Concourse)
    ('subway-undercity', '72000000-0000-4000-8000-000000000041'::uuid, 'turnstile-cam', 'Turnstile Cam', 1, 2.0, 2.0),
    ('subway-undercity', '72000000-0000-4000-8000-000000000042'::uuid, 'ticket-kiosk', 'Ticket Kiosk', 2, 8.0, 2.0),
    ('subway-undercity', '72000000-0000-4000-8000-000000000043'::uuid, 'platform-relay', 'Platform Relay', 3, 14.0, 2.0),
    ('subway-undercity', '72000000-0000-4000-8000-000000000044'::uuid, 'line-announce', 'Line Announce', 4, 20.0, 2.0),
    ('subway-undercity', '72000000-0000-4000-8000-000000000045'::uuid, 'transit-signage', 'Transit Signage', 5, 3.0, 10.0),
    ('subway-undercity', '72000000-0000-4000-8000-000000000046'::uuid, 'metro-bulletins', 'Metro Bulletins', 6, 11.0, 10.0),
    ('subway-undercity', '72000000-0000-4000-8000-000000000047'::uuid, 'route-archives', 'Route Archives', 7, 19.0, 10.0),
    -- Lv 5: Holo Bazaar (Central Plaza Courtyard)
    ('holo-bazaar', '72000000-0000-4000-8000-000000000051'::uuid, 'lantern-stall', 'Lantern Stall', 1, 2.0, 2.0),
    ('holo-bazaar', '72000000-0000-4000-8000-000000000052'::uuid, 'vendor-alley', 'Vendor Alley', 2, 11.0, 2.0),
    ('holo-bazaar', '72000000-0000-4000-8000-000000000053'::uuid, 'bazaar-arcade', 'Bazaar Arcade', 3, 20.0, 2.0),
    ('holo-bazaar', '72000000-0000-4000-8000-000000000054'::uuid, 'holo-kiosk', 'Holo Kiosk', 4, 2.0, 7.0),
    ('holo-bazaar', '72000000-0000-4000-8000-000000000055'::uuid, 'neon-pawnshop', 'Neon Pawnshop', 5, 20.0, 7.0),
    ('holo-bazaar', '72000000-0000-4000-8000-000000000056'::uuid, 'ledger-tent', 'Ledger Tent', 6, 5.0, 11.0),
    ('holo-bazaar', '72000000-0000-4000-8000-000000000057'::uuid, 'guild-exchange', 'Guild Exchange', 7, 17.0, 11.0),
    -- Lv 6: Data Vaults (Server Canyon)
    ('data-vaults', '72000000-0000-4000-8000-000000000061'::uuid, 'optic-bay', 'Optic Bay', 1, 2.0, 2.0),
    ('data-vaults', '72000000-0000-4000-8000-000000000062'::uuid, 'echo-node', 'Echo Node', 2, 10.0, 2.0),
    ('data-vaults', '72000000-0000-4000-8000-000000000063'::uuid, 'relay-rack', 'Relay Rack', 3, 18.0, 2.0),
    ('data-vaults', '72000000-0000-4000-8000-000000000064'::uuid, 'cold-storage', 'Cold Storage', 4, 6.0, 7.0),
    ('data-vaults', '72000000-0000-4000-8000-000000000065'::uuid, 'cipher-desk', 'Cipher Desk', 5, 16.0, 7.0),
    ('data-vaults', '72000000-0000-4000-8000-000000000066'::uuid, 'index-vault', 'Index Vault', 6, 4.0, 11.0),
    ('data-vaults', '72000000-0000-4000-8000-000000000067'::uuid, 'core-archive', 'Core Archive', 7, 19.0, 11.0),
    -- Lv 7: Skyway District (Elevated Skyway)
    ('skyway-district', '72000000-0000-4000-8000-000000000071'::uuid, 'cloud-deck', 'Cloud Deck', 1, 2.0, 3.0),
    ('skyway-district', '72000000-0000-4000-8000-000000000072'::uuid, 'sky-terminal', 'Sky Terminal', 2, 9.0, 3.0),
    ('skyway-district', '72000000-0000-4000-8000-000000000073'::uuid, 'aerial-lounge', 'Aerial Lounge', 3, 16.0, 3.0),
    ('skyway-district', '72000000-0000-4000-8000-000000000074'::uuid, 'flight-beacon', 'Flight Beacon', 4, 21.0, 3.0),
    ('skyway-district', '72000000-0000-4000-8000-000000000075'::uuid, 'glass-gallery', 'Glass Gallery', 5, 3.0, 10.0),
    ('skyway-district', '72000000-0000-4000-8000-000000000076'::uuid, 'monorail-press', 'Monorail Press', 6, 11.0, 10.0),
    ('skyway-district', '72000000-0000-4000-8000-000000000077'::uuid, 'penthouse-brief', 'Penthouse Brief', 7, 19.0, 10.0),
    -- Lv 8: Corpo Spire (Terraced Courtyard)
    ('corpo-spire', '72000000-0000-4000-8000-000000000081'::uuid, 'atrium-gate', 'Atrium Gate', 1, 2.0, 2.0),
    ('corpo-spire', '72000000-0000-4000-8000-000000000082'::uuid, 'concierge-desk', 'Concierge Desk', 2, 11.0, 2.0),
    ('corpo-spire', '72000000-0000-4000-8000-000000000083'::uuid, 'boardroom-west', 'Boardroom West', 3, 20.0, 2.0),
    ('corpo-spire', '72000000-0000-4000-8000-000000000084'::uuid, 'auditorium-hall', 'Auditorium Hall', 4, 2.0, 7.0),
    ('corpo-spire', '72000000-0000-4000-8000-000000000085'::uuid, 'policy-annex', 'Policy Annex', 5, 20.0, 7.0),
    ('corpo-spire', '72000000-0000-4000-8000-000000000086'::uuid, 'compliance-wing', 'Compliance Wing', 6, 4.0, 11.0),
    ('corpo-spire', '72000000-0000-4000-8000-000000000087'::uuid, 'executive-vault', 'Executive Vault', 7, 18.0, 11.0),
    -- Lv 9: Orbital Elevator (Launch Deck)
    ('orbital-elevator', '72000000-0000-4000-8000-000000000091'::uuid, 'gantry-alpha', 'Gantry Alpha', 1, 3.0, 2.0),
    ('orbital-elevator', '72000000-0000-4000-8000-000000000092'::uuid, 'comms-array', 'Comms Array', 2, 11.0, 2.0),
    ('orbital-elevator', '72000000-0000-4000-8000-000000000093'::uuid, 'crew-airlock', 'Crew Airlock', 3, 19.0, 2.0),
    ('orbital-elevator', '72000000-0000-4000-8000-000000000094'::uuid, 'telemetry-deck', 'Telemetry Deck', 4, 2.0, 7.0),
    ('orbital-elevator', '72000000-0000-4000-8000-000000000095'::uuid, 'payload-bay', 'Payload Bay', 5, 20.0, 7.0),
    ('orbital-elevator', '72000000-0000-4000-8000-000000000096'::uuid, 'flight-manifest', 'Flight Manifest', 6, 4.0, 11.0),
    ('orbital-elevator', '72000000-0000-4000-8000-000000000097'::uuid, 'orbital-briefing', 'Orbital Briefing', 7, 18.0, 11.0),
    -- Lv 10: NEXUS Citadel (Citadel Sanctum)
    ('nexus-citadel', '72000000-0000-4000-8000-0000000000a1'::uuid, 'outer-bastion', 'Outer Bastion', 1, 2.0, 2.0),
    ('nexus-citadel', '72000000-0000-4000-8000-0000000000a2'::uuid, 'oracle-chamber', 'Oracle Chamber', 2, 11.0, 2.0),
    ('nexus-citadel', '72000000-0000-4000-8000-0000000000a3'::uuid, 'council-hall', 'Council Hall', 3, 20.0, 2.0),
    ('nexus-citadel', '72000000-0000-4000-8000-0000000000a4'::uuid, 'signal-sanctum', 'Signal Sanctum', 4, 2.0, 7.0),
    ('nexus-citadel', '72000000-0000-4000-8000-0000000000a5'::uuid, 'lexicon-forge', 'Lexicon Forge', 5, 20.0, 7.0),
    ('nexus-citadel', '72000000-0000-4000-8000-0000000000a6'::uuid, 'codex-rotunda', 'Codex Rotunda', 6, 4.0, 11.0),
    ('nexus-citadel', '72000000-0000-4000-8000-0000000000a7'::uuid, 'apex-archive', 'Apex Archive', 7, 18.0, 11.0)
) AS data(map_slug, id, slug, title, part, x, y)
WHERE map.slug = data.map_slug
  AND NOT EXISTS (
      SELECT 1 FROM map_locations existing
      WHERE existing.map_id = map.id AND existing.slug = data.slug
  )
  AND NOT EXISTS (
      SELECT 1 FROM map_locations existing
      WHERE existing.map_id = map.id
        AND existing.kind = 'training'
        AND existing.status = 'published'
        AND existing.toeic_part = data.part
  );

-- Enforce coverage of all seven published training Parts on all 10 world maps.
DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM (
            VALUES
                ('night-city'),
                ('neon-docks'),
                ('iron-foundry'),
                ('subway-undercity'),
                ('holo-bazaar'),
                ('data-vaults'),
                ('skyway-district'),
                ('corpo-spire'),
                ('orbital-elevator'),
                ('nexus-citadel')
        ) AS expected(slug)
        LEFT JOIN game_maps m ON m.slug = expected.slug AND m.status = 'published'
        LEFT JOIN map_locations loc ON loc.map_id = m.id AND loc.kind = 'training' AND loc.status = 'published'
        GROUP BY expected.slug, m.id
        HAVING m.id IS NULL OR count(DISTINCT loc.toeic_part) <> 7
    ) THEN
        RAISE EXCEPTION 'All 10 published world maps must cover all seven published training Parts';
    END IF;
END $$;
