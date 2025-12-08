-- Initial migration: create extensions, types, tables and indexes
-- Enable required extensions
CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS postgis;

-- ENUM types
CREATE TYPE role_enum AS ENUM ('client','provider','admin');
CREATE TYPE contact_method_enum AS ENUM ('chat','phone','email');
CREATE TYPE location_type_enum AS ENUM ('home','business','service_area');
CREATE TYPE price_type_enum AS ENUM ('fixed','hourly','quote_based');
CREATE TYPE urgency_enum AS ENUM ('low','medium','high','emergency');
CREATE TYPE request_status_enum AS ENUM ('open','bidding','assigned','in_progress','completed','cancelled','disputed');
CREATE TYPE bid_status_enum AS ENUM ('submitted','accepted','rejected','withdrawn');
CREATE TYPE assignment_status_enum AS ENUM ('scheduled','in_progress','completed','cancelled');
CREATE TYPE message_type_enum AS ENUM ('text','image','file','system');
CREATE TYPE payment_status_enum AS ENUM ('pending','processing','completed','failed','refunded');
CREATE TYPE verification_status_enum AS ENUM ('pending','verified','rejected');
CREATE TYPE media_type_enum AS ENUM ('image','document');
CREATE TYPE dispute_status_enum AS ENUM ('open','under_review','resolved','cancelled');

-- Core user tables
CREATE TABLE users (
    user_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    phone VARCHAR(20),
    password_hash VARCHAR(255) NOT NULL,
    role role_enum NOT NULL,
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    avatar_url VARCHAR(500),
    is_verified BOOLEAN DEFAULT false,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE clients (
    client_id UUID PRIMARY KEY REFERENCES users(user_id) ON DELETE CASCADE,
    default_location_id UUID,
    preferred_contact_method contact_method_enum,
    created_at TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE providers (
    provider_id UUID PRIMARY KEY REFERENCES users(user_id) ON DELETE CASCADE,
    business_name VARCHAR(255),
    business_description TEXT,
    years_of_experience INTEGER,
    is_individual BOOLEAN DEFAULT true,
    team_size INTEGER DEFAULT 1,
    is_verified BOOLEAN DEFAULT false,
    verification_status verification_status_enum DEFAULT 'pending',
    average_rating NUMERIC(3,2) DEFAULT 0.00,
    total_reviews INTEGER DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT now()
);

-- Locations and geography (PostGIS)
CREATE TABLE locations (
    location_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(user_id) ON DELETE SET NULL,
    address TEXT NOT NULL,
    city VARCHAR(100) NOT NULL,
    state VARCHAR(100),
    country VARCHAR(100) NOT NULL,
    postal_code VARCHAR(20),
    coordinates GEOGRAPHY(Point,4326) NOT NULL,
    is_primary BOOLEAN DEFAULT false,
    location_type location_type_enum NOT NULL,
    created_at TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE provider_service_areas (
    area_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider_id UUID REFERENCES providers(provider_id) ON DELETE CASCADE,
    location_id UUID REFERENCES locations(location_id) ON DELETE SET NULL,
    coverage_radius_km INTEGER,
    polygon_coordinates GEOGRAPHY(Polygon,4326),
    area_name VARCHAR(100),
    created_at TIMESTAMPTZ DEFAULT now()
);

-- Categories & Services
CREATE TABLE service_groups (
    group_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    group_name VARCHAR(100) UNIQUE NOT NULL,
    group_description TEXT,
    icon_url VARCHAR(500),
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE categories (
    category_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    category_name VARCHAR(100) UNIQUE NOT NULL,
    category_description TEXT,
    icon_url VARCHAR(500),
    is_active BOOLEAN DEFAULT true,
    created_by UUID REFERENCES users(user_id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE category_groups (
    category_id UUID REFERENCES categories(category_id) ON DELETE CASCADE,
    group_id UUID REFERENCES service_groups(group_id) ON DELETE CASCADE,
    PRIMARY KEY (category_id, group_id)
);

CREATE TABLE provider_services (
    provider_service_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider_id UUID REFERENCES providers(provider_id) ON DELETE CASCADE,
    category_id UUID REFERENCES categories(category_id) ON DELETE CASCADE,
    description TEXT,
    base_price NUMERIC(10,2),
    price_type price_type_enum NOT NULL,
    min_price NUMERIC(10,2),
    max_price NUMERIC(10,2),
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT now(),
    UNIQUE(provider_id, category_id)
);

-- Requests & Bidding
CREATE TABLE service_requests (
    request_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    client_id UUID REFERENCES clients(client_id) ON DELETE CASCADE,
    category_id UUID REFERENCES categories(category_id) ON DELETE SET NULL,
    title VARCHAR(200) NOT NULL,
    description TEXT NOT NULL,
    location_id UUID REFERENCES locations(location_id) ON DELETE SET NULL,
    urgency urgency_enum DEFAULT 'medium',
    preferred_date DATE,
    preferred_time TIME,
    budget_min NUMERIC(10,2),
    budget_max NUMERIC(10,2),
    bidding_end_time TIMESTAMPTZ NOT NULL,
    status request_status_enum DEFAULT 'open',
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE request_media (
    media_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    request_id UUID REFERENCES service_requests(request_id) ON DELETE CASCADE,
    media_type media_type_enum NOT NULL,
    media_url VARCHAR(500) NOT NULL,
    uploaded_at TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE bids (
    bid_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    request_id UUID REFERENCES service_requests(request_id) ON DELETE CASCADE,
    provider_id UUID REFERENCES providers(provider_id) ON DELETE CASCADE,
    amount NUMERIC(10,2) NOT NULL,
    proposal_text TEXT NOT NULL,
    estimated_hours INTEGER,
    estimated_completion_days INTEGER,
    bid_status bid_status_enum DEFAULT 'submitted',
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now(),
    UNIQUE(request_id, provider_id)
);

CREATE TABLE bid_revisions (
    revision_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    bid_id UUID REFERENCES bids(bid_id) ON DELETE CASCADE,
    amount NUMERIC(10,2) NOT NULL,
    proposal_text TEXT NOT NULL,
    revision_number INTEGER NOT NULL,
    created_at TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE service_assignments (
    assignment_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    request_id UUID REFERENCES service_requests(request_id) ON DELETE CASCADE,
    bid_id UUID REFERENCES bids(bid_id) ON DELETE SET NULL,
    assigned_at TIMESTAMPTZ DEFAULT now(),
    agreed_amount NUMERIC(10,2) NOT NULL,
    agreed_terms TEXT,
    assignment_status assignment_status_enum DEFAULT 'scheduled'
);

-- Communication & Chat
CREATE TABLE conversations (
    conversation_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    request_id UUID REFERENCES service_requests(request_id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ DEFAULT now(),
    last_message_at TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE conversation_participants (
    conversation_id UUID REFERENCES conversations(conversation_id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
    joined_at TIMESTAMPTZ DEFAULT now(),
    PRIMARY KEY (conversation_id, user_id)
);

CREATE TABLE messages (
    message_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id UUID REFERENCES conversations(conversation_id) ON DELETE CASCADE,
    sender_id UUID REFERENCES users(user_id) ON DELETE SET NULL,
    message_text TEXT,
    message_type message_type_enum DEFAULT 'text',
    media_url VARCHAR(500),
    is_read BOOLEAN DEFAULT false,
    sent_at TIMESTAMPTZ DEFAULT now()
);

-- Payments & Reviews
CREATE TABLE payments (
    payment_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    assignment_id UUID REFERENCES service_assignments(assignment_id) ON DELETE SET NULL,
    client_id UUID REFERENCES clients(client_id) ON DELETE SET NULL,
    provider_id UUID REFERENCES providers(provider_id) ON DELETE SET NULL,
    amount NUMERIC(10,2) NOT NULL,
    payment_status payment_status_enum DEFAULT 'pending',
    payment_method VARCHAR(100),
    transaction_id VARCHAR(255),
    paid_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE reviews (
    review_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    assignment_id UUID REFERENCES service_assignments(assignment_id) ON DELETE CASCADE,
    client_id UUID REFERENCES clients(client_id) ON DELETE SET NULL,
    provider_id UUID REFERENCES providers(provider_id) ON DELETE SET NULL,
    rating INTEGER CHECK (rating >= 1 AND rating <= 5),
    review_text TEXT,
    is_verified BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ DEFAULT now(),
    UNIQUE (assignment_id)
);

-- Documents & Verification
CREATE TABLE document_types (
    type_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    type_name VARCHAR(100) UNIQUE NOT NULL,
    required_for_providers BOOLEAN DEFAULT false,
    required_for_clients BOOLEAN DEFAULT false,
    description TEXT
);

CREATE TABLE user_documents (
    document_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
    document_type_id UUID REFERENCES document_types(type_id) ON DELETE SET NULL,
    document_url VARCHAR(500) NOT NULL,
    verification_status verification_status_enum DEFAULT 'pending',
    verified_by UUID REFERENCES users(user_id) ON DELETE SET NULL,
    verified_at TIMESTAMPTZ,
    rejection_reason TEXT,
    uploaded_at TIMESTAMPTZ DEFAULT now(),
    expires_at TIMESTAMPTZ
);

-- Disputes & Admin
CREATE TABLE disputes (
    dispute_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    assignment_id UUID REFERENCES service_assignments(assignment_id) ON DELETE SET NULL,
    raised_by UUID REFERENCES users(user_id) ON DELETE SET NULL,
    dispute_reason TEXT NOT NULL,
    dispute_status dispute_status_enum DEFAULT 'open',
    resolution TEXT,
    resolved_by UUID REFERENCES users(user_id) ON DELETE SET NULL,
    resolved_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE notifications (
    notification_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(user_id) ON DELETE CASCADE,
    title VARCHAR(200) NOT NULL,
    message TEXT NOT NULL,
    notification_type VARCHAR(50) NOT NULL,
    is_read BOOLEAN DEFAULT false,
    related_entity_type VARCHAR(50),
    related_entity_id UUID,
    created_at TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE admin_actions (
    action_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    admin_id UUID REFERENCES users(user_id) ON DELETE SET NULL,
    action_type VARCHAR(100) NOT NULL,
    target_entity_type VARCHAR(50),
    target_entity_id UUID,
    description TEXT NOT NULL,
    ip_address INET,
    performed_at TIMESTAMPTZ DEFAULT now()
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_locations_coordinates ON locations USING GIST(coordinates);
CREATE INDEX IF NOT EXISTS idx_service_requests_location ON service_requests(location_id);
CREATE INDEX IF NOT EXISTS idx_service_requests_category ON service_requests(category_id);
CREATE INDEX IF NOT EXISTS idx_service_requests_status ON service_requests(status);
CREATE INDEX IF NOT EXISTS idx_bids_request_provider ON bids(request_id, provider_id);
CREATE INDEX IF NOT EXISTS idx_provider_services_category ON provider_services(category_id);
CREATE INDEX IF NOT EXISTS idx_messages_conversation ON messages(conversation_id, sent_at);
CREATE INDEX IF NOT EXISTS idx_notifications_user ON notifications(user_id, created_at);

-- Trigger helpers: keep updated_at columns current (optional)
CREATE OR REPLACE FUNCTION trigger_set_timestamp()
RETURNS TRIGGER AS $$
BEGIN
   NEW.updated_at = now();
   RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Attach trigger to tables that have updated_at
CREATE TRIGGER trg_service_requests_updated_at
BEFORE UPDATE ON service_requests
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_timestamp();

CREATE TRIGGER trg_bids_updated_at
BEFORE UPDATE ON bids
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_timestamp();

-- End of migration
