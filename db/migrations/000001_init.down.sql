-- Down migration: drop tables, types and triggers in reverse order
DROP TRIGGER IF EXISTS trg_bids_updated_at ON bids;
DROP TRIGGER IF EXISTS trg_service_requests_updated_at ON service_requests;
DROP FUNCTION IF EXISTS trigger_set_timestamp();

DROP INDEX IF EXISTS idx_notifications_user;
DROP INDEX IF EXISTS idx_messages_conversation;
DROP INDEX IF EXISTS idx_provider_services_category;
DROP INDEX IF EXISTS idx_bids_request_provider;
DROP INDEX IF EXISTS idx_service_requests_status;
DROP INDEX IF EXISTS idx_service_requests_category;
DROP INDEX IF EXISTS idx_service_requests_location;
DROP INDEX IF EXISTS idx_locations_coordinates;

DROP TABLE IF EXISTS admin_actions CASCADE;
DROP TABLE IF EXISTS notifications CASCADE;
DROP TABLE IF EXISTS disputes CASCADE;
DROP TABLE IF EXISTS user_documents CASCADE;
DROP TABLE IF EXISTS document_types CASCADE;
DROP TABLE IF EXISTS reviews CASCADE;
DROP TABLE IF EXISTS payments CASCADE;
DROP TABLE IF EXISTS messages CASCADE;
DROP TABLE IF EXISTS conversation_participants CASCADE;
DROP TABLE IF EXISTS conversations CASCADE;
DROP TABLE IF EXISTS service_assignments CASCADE;
DROP TABLE IF EXISTS bid_revisions CASCADE;
DROP TABLE IF EXISTS bids CASCADE;
DROP TABLE IF EXISTS request_media CASCADE;
DROP TABLE IF EXISTS service_requests CASCADE;
DROP TABLE IF EXISTS provider_services CASCADE;
DROP TABLE IF EXISTS category_groups CASCADE;
DROP TABLE IF EXISTS categories CASCADE;
DROP TABLE IF EXISTS service_groups CASCADE;
DROP TABLE IF EXISTS provider_service_areas CASCADE;
DROP TABLE IF EXISTS locations CASCADE;
DROP TABLE IF EXISTS providers CASCADE;
DROP TABLE IF EXISTS clients CASCADE;
DROP TABLE IF EXISTS users CASCADE;

-- Drop enum types
DROP TYPE IF EXISTS dispute_status_enum;
DROP TYPE IF EXISTS media_type_enum;
DROP TYPE IF EXISTS verification_status_enum;
DROP TYPE IF EXISTS payment_status_enum;
DROP TYPE IF EXISTS message_type_enum;
DROP TYPE IF EXISTS assignment_status_enum;
DROP TYPE IF EXISTS bid_status_enum;
DROP TYPE IF EXISTS request_status_enum;
DROP TYPE IF EXISTS urgency_enum;
DROP TYPE IF EXISTS price_type_enum;
DROP TYPE IF EXISTS location_type_enum;
DROP TYPE IF EXISTS contact_method_enum;
DROP TYPE IF EXISTS role_enum;

-- Note: extensions are left intact; drop them manually if desired
