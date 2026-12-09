CREATE EXTENSION IF NOT EXISTS postgis;

CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    full_name TEXT NOT NULL,
    username TEXT NOT NULL UNIQUE,
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    phone TEXT,
    bio TEXT,
    membership_tier TEXT NOT NULL DEFAULT 'Free',
    circular_score INTEGER NOT NULL DEFAULT 780,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS user_preferences (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    main_goal TEXT,
    usual_behavior TEXT,
    priority_factor TEXT,
    good_item_action TEXT,
    distance_priority TEXT,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS locations (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    category TEXT NOT NULL CHECK (category IN ('Donate', 'Repair', 'Recycle', 'Sell')),
    area TEXT,
    address TEXT,
    hours TEXT,
    is_open BOOLEAN NOT NULL DEFAULT FALSE,
    rating NUMERIC,
    reviews_count INTEGER NOT NULL DEFAULT 0,
    lat DOUBLE PRECISION NOT NULL,
    lng DOUBLE PRECISION NOT NULL,
    geom GEOGRAPHY(Point, 4326) NOT NULL,
    tags TEXT[] NOT NULL DEFAULT '{}',
    about TEXT,
    image_url TEXT
);

CREATE INDEX IF NOT EXISTS locations_geom_gist_idx
    ON locations USING GIST (geom);

CREATE TABLE IF NOT EXISTS activities (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    location_id INTEGER NOT NULL REFERENCES locations(id) ON DELETE CASCADE,
    item_name TEXT NOT NULL,
    recommended_action TEXT,
    status TEXT NOT NULL CHECK (status IN ('Donated', 'Listed', 'In Progress', 'Completed')),
    waste_diverted_kg NUMERIC NOT NULL DEFAULT 0,
    co2_saved_kg NUMERIC NOT NULL DEFAULT 0,
    image_url TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS scans (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    item_name TEXT,
    classification TEXT NOT NULL,
    recommended_action TEXT NOT NULL,
    image_url TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS scans_user_created_at_idx
    ON scans (user_id, created_at DESC);

CREATE INDEX IF NOT EXISTS activities_user_created_at_idx
    ON activities (user_id, created_at DESC);

CREATE TABLE IF NOT EXISTS saved_places (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    location_id INTEGER NOT NULL REFERENCES locations(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, location_id)
);

CREATE TABLE IF NOT EXISTS notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    category TEXT NOT NULL CHECK (category IN ('updates', 'reminders', 'activities')),
    title TEXT NOT NULL,
    message TEXT NOT NULL,
    is_read BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS ai_chat_messages (
    id BIGSERIAL PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    sender VARCHAR(16) NOT NULL CHECK (sender IN ('user', 'assistant')),
    message TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS ai_chat_messages_user_created_at_idx
    ON ai_chat_messages (user_id, created_at DESC, id DESC);

INSERT INTO locations (
    name, category, area, address, hours, is_open, rating, reviews_count,
    lat, lng, geom, tags, about, image_url
)
VALUES
    (
        'Rumah Amal Salman', 'Donate', 'Lb. Siliwangi',
        'Jl. Gelap Nyawang No. 4, Lb. Siliwangi, Bandung', '08:00 - 17:00',
        TRUE, 4.9, 122, -6.8936, 107.6111,
        ST_SetSRID(ST_MakePoint(107.6111, -6.8936), 4326)::geography,
        ARRAY['Prayer Items', 'Books', 'Clothes'],
        'Rumah Amal Salman is a charitable organization that supports communities through social and humanitarian programs. Users can donate useful items to help people in need.',
        'https://images.unsplash.com/photo-1593113598332-cd288d649433?auto=format&fit=crop&w=800&q=80'
    ),
    (
        'OtoXpert Bandung Peta', 'Repair', 'Astanaanyar',
        'Jl. Peta No. 42, Kec. Astanaanyar, Bandung', '08:00 - 18:00',
        TRUE, 4.9, 689, -6.9325, 107.5968,
        ST_SetSRID(ST_MakePoint(107.5968, -6.9325), 4326)::geography,
        ARRAY['Car Service', 'Electronics', 'Brakes'],
        'OtoXpert is a certified repair and maintenance center offering component refurbishment, diagnostics, and sustainable vehicle care.',
        'https://images.unsplash.com/photo-1619642751034-765dfdf7c58e?auto=format&fit=crop&w=800&q=80'
    ),
    (
        'BABE BArang BEkas', 'Sell', 'Cihapit',
        'Jl. L.L.R.E. Martadinata No. 111, Cihapit, Bandung', '09:00 - 21:00',
        TRUE, 3.9, 1221, -6.9082, 107.6254,
        ST_SetSRID(ST_MakePoint(107.6254, -6.9082), 4326)::geography,
        ARRAY['Furniture', 'Household', 'Clothes'],
        'BABE is a well-known secondhand store in Bandung where people can buy and sell pre-owned goods, giving used items a second chance to be reused.',
        'https://images.unsplash.com/photo-1555041469-a586c61ea9bc?auto=format&fit=crop&w=800&q=80'
    ),
    (
        'GreenTech Recycling Center', 'Repair', 'Andir',
        'Jl. Kebon Jati No. 88, Kec. Andir, Bandung', '09:00 - 17:00',
        TRUE, 5.0, 94, -6.9148, 107.5855,
        ST_SetSRID(ST_MakePoint(107.5855, -6.9148), 4326)::geography,
        ARRAY['Electronics', 'Gadgets', 'Appliances'],
        'Dedicated electronics repair and component recovery hub helping citizens extend the lifespan of laptops, smartphones, and home appliances.',
        'https://images.unsplash.com/photo-1597872200969-2b65d56bd16b?auto=format&fit=crop&w=800&q=80'
    ),
    (
        'Bandung Pasar Loak', 'Sell', 'Astanaanyar',
        'Jl. Astana Anyar No. 140, Bandung', '08:00 - 18:00',
        TRUE, 4.3, 412, -6.9246, 107.6015,
        ST_SetSRID(ST_MakePoint(107.6015, -6.9246), 4326)::geography,
        ARRAY['Furniture', 'Electronics', 'Household'],
        'Community thrift and secondhand marketplace connecting sellers and buyers for vintage goods, spare parts, and household items.',
        'https://images.unsplash.com/photo-1531058020387-3be344556be6?auto=format&fit=crop&w=800&q=80'
    ),
    (
        'Bank Sampah Resik', 'Recycle', 'Kiaracondong',
        'Jl. Babakan Sari No. 64, Kec. Kiaracondong, Bandung', '09:00 - 16:00',
        TRUE, 5.0, 48, -6.9242, 107.6465,
        ST_SetSRID(ST_MakePoint(107.6465, -6.9242), 4326)::geography,
        ARRAY['Plastic', 'Glass', 'Metal'],
        'Bank Sampah Resik is a community recycling center where residents can sort and drop off recyclable waste for proper processing and material recovery.',
        'https://images.unsplash.com/photo-1532996122724-e3c354a0b15b?auto=format&fit=crop&w=800&q=80'
    ),
    (
        'Bank Sampah Induk Kota Bandung', 'Recycle', 'Babakan Sari',
        'Jl. Babakan Sari I No. 64, Kiaracondong, Bandung', '08:00 - 17:00',
        TRUE, 4.5, 185, -6.9278, 107.6512,
        ST_SetSRID(ST_MakePoint(107.6512, -6.9278), 4326)::geography,
        ARRAY['Plastic', 'Paper', 'Electronics'],
        'Main municipal waste bank in Bandung facilitating sorted waste collection, e-waste drop-off, and circular economy education.',
        'https://images.unsplash.com/photo-1611284446314-60a58ac0deb9?auto=format&fit=crop&w=800&q=80'
    ),
    (
        'Sedekah Barang Bandung', 'Donate', 'Cisaranten',
        'Jl. Cisaranten Kulon No. 29, Arcamanik, Bandung', '08:30 - 17:00',
        TRUE, 4.2, 76, -6.9295, 107.6742,
        ST_SetSRID(ST_MakePoint(107.6742, -6.9295), 4326)::geography,
        ARRAY['Clothes', 'Books', 'Furniture'],
        'Social donation hub collecting wearable clothes, children''s books, and usable home goods to distribute to underprivileged families.',
        'https://images.unsplash.com/photo-1488521787991-ed7bbaae773c?auto=format&fit=crop&w=800&q=80'
    )
ON CONFLICT (name) DO UPDATE SET
    category = EXCLUDED.category,
    area = EXCLUDED.area,
    address = EXCLUDED.address,
    hours = EXCLUDED.hours,
    is_open = EXCLUDED.is_open,
    rating = EXCLUDED.rating,
    reviews_count = EXCLUDED.reviews_count,
    lat = EXCLUDED.lat,
    lng = EXCLUDED.lng,
    geom = EXCLUDED.geom,
    tags = EXCLUDED.tags,
    about = EXCLUDED.about,
    image_url = EXCLUDED.image_url;
