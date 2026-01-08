-- Create coupons table
CREATE TABLE IF NOT EXISTS coupons (
  id SERIAL PRIMARY KEY,
  name VARCHAR(255) UNIQUE NOT NULL,
  amount INT NOT NULL,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create claims table
CREATE TABLE IF NOT EXISTS claims (
  id SERIAL PRIMARY KEY,
  user_id VARCHAR(255) NOT NULL,
  coupon_name VARCHAR(255) NOT NULL REFERENCES coupons(name),
  claimed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  UNIQUE(user_id, coupon_name)
);

-- Create index for efficient lookups
CREATE INDEX IF NOT EXISTS idx_claims_user_coupon ON claims(user_id, coupon_name);
CREATE INDEX IF NOT EXISTS idx_claims_coupon ON claims(coupon_name);
