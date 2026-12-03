-- The world catalogue may have existed before this migration. Without an
-- ownership marker we cannot distinguish seeded maps/zones from prior content;
-- leave them intact rather than deleting operator-owned locations on rollback.
DROP TABLE learner_map_unlocks;
