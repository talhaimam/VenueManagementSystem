-- Rollback Initial Schema

-- Drop triggers
DROP TRIGGER IF EXISTS update_users_updated_at ON users;
DROP TRIGGER IF EXISTS update_venues_updated_at ON venues;
DROP TRIGGER IF EXISTS update_bookings_updated_at ON bookings;
DROP TRIGGER IF EXISTS update_bids_updated_at ON bids;

-- Drop function
DROP FUNCTION IF EXISTS update_updated_at_column();

-- Drop indexes
DROP INDEX IF EXISTS idx_users_email;
DROP INDEX IF EXISTS idx_users_user_type;
DROP INDEX IF EXISTS idx_users_country;

DROP INDEX IF EXISTS idx_venues_admin_id;
DROP INDEX IF EXISTS idx_venues_country;
DROP INDEX IF EXISTS idx_venues_is_active;
DROP INDEX IF EXISTS idx_venues_is_biddable;

DROP INDEX IF EXISTS idx_bookings_venue_id;
DROP INDEX IF EXISTS idx_bookings_user_id;
DROP INDEX IF EXISTS idx_bookings_status;
DROP INDEX IF EXISTS idx_bookings_dates;

DROP INDEX IF EXISTS idx_bids_venue_id;
DROP INDEX IF EXISTS idx_bids_user_id;
DROP INDEX IF EXISTS idx_bids_status;

-- Drop tables (in reverse order due to foreign key constraints)
DROP TABLE IF EXISTS bids;
DROP TABLE IF EXISTS bookings;
DROP TABLE IF EXISTS venues;
DROP TABLE IF EXISTS users;
