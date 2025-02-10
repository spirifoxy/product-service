-- Create "products" table
CREATE TABLE "public"."products" ("id" bigserial NOT NULL, "name" character varying(255) NOT NULL, "description" text NOT NULL, "price" numeric(10,2) NOT NULL, "created_at" timestamp NOT NULL, "updated_at" timestamp NOT NULL, PRIMARY KEY ("id"));
-- Create "product_ratings" table
CREATE TABLE "public"."product_ratings" ("product_id" bigint NOT NULL, "average_rating" numeric(3,2) NOT NULL, "updated_at" timestamp NOT NULL, PRIMARY KEY ("product_id"), CONSTRAINT "product_ratings_product_id_fkey" FOREIGN KEY ("product_id") REFERENCES "public"."products" ("id") ON UPDATE NO ACTION ON DELETE CASCADE);
-- Create "reviews" table
CREATE TABLE "public"."reviews" ("id" bigserial NOT NULL, "product_id" bigint NOT NULL, "first_name" character varying(100) NOT NULL, "last_name" character varying(100) NOT NULL, "text" text NOT NULL, "rating" integer NOT NULL, "created_at" timestamp NOT NULL, "updated_at" timestamp NOT NULL, PRIMARY KEY ("id"), CONSTRAINT "reviews_product_id_fkey" FOREIGN KEY ("product_id") REFERENCES "public"."products" ("id") ON UPDATE NO ACTION ON DELETE CASCADE, CONSTRAINT "reviews_rating_check" CHECK ((rating >= 1) AND (rating <= 5)));
