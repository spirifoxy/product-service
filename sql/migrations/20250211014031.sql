-- Modify "product_ratings" table
ALTER TABLE "public"."product_ratings" ALTER COLUMN "updated_at" SET DEFAULT now();
-- Modify "products" table
ALTER TABLE "public"."products" ALTER COLUMN "created_at" SET DEFAULT now(), ALTER COLUMN "updated_at" SET DEFAULT now();
-- Modify "reviews" table
ALTER TABLE "public"."reviews" ALTER COLUMN "created_at" SET DEFAULT now(), ALTER COLUMN "updated_at" SET DEFAULT now();
