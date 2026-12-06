CREATE TABLE users (id bigint PRIMARY KEY, email text);
CREATE TABLE attachment_binaries (id bigint PRIMARY KEY, binary_content bytea);
CREATE TABLE documents (
  "id" bigint,
  "uuid" uuid,
  "document_type" text,
  "document_state" text,
  "document_source" text,
  "url" text,
  "domain" text,
  "title" text,
  "header" text,
  "description" text,
  "content" text,
  "has_document_changed" boolean,
  "order" bigint,
  "created_at" timestamptz,
  "updated_at" timestamptz,
  "last_used_at" timestamptz,
  user_id bigint
);
CREATE TABLE catalogs (
  "id" bigint,
  "uuid" uuid,
  "parent_catalog_id" bigint,
  "name" text,
  "color" text,
  "order" bigint,
  "catalog_state" text,
  "catalog_source" text,
  "created_at" timestamptz,
  "updated_at" timestamptz,
  user_id bigint
);
CREATE TABLE tags (
  "id" bigint,
  "uuid" uuid,
  "name" text,
  "description" text,
  "color" text,
  "order" bigint,
  "tag_source" text,
  "created_at" timestamptz,
  "updated_at" timestamptz,
  user_id bigint
);
CREATE TABLE rules (
  "id" bigint,
  "uuid" uuid,
  "rule_type" text,
  "object_id" bigint,
  "match_type" text,
  "match_pattern" text,
  "is_active" boolean,
  "created_at" timestamptz,
  "updated_at" timestamptz,
  user_id bigint
);
CREATE TABLE workpods (
  "id" bigint,
  "uuid" uuid,
  "name" text,
  "workpod_state" text,
  "workpod_source" text,
  "created_at" timestamptz,
  "updated_at" timestamptz,
  "last_document_change_at" timestamptz,
  user_id bigint
);
CREATE TABLE workspaces (
  "id" bigint,
  "uuid" uuid,
  "name" text,
  "color" text,
  "order" bigint,
  "workspace_state" text,
  "workspace_source" text,
  "created_at" timestamptz,
  "updated_at" timestamptz,
  user_id bigint
);
CREATE TABLE pins (
  id bigint,
  "uuid" uuid,
  "pin_type" text,
  "pin_target" text,
  "object_id" bigint,
  "created_at" timestamptz,
  user_id bigint
);
CREATE TABLE document_to_catalogs (
  id bigint,
  "document_id" bigint,
  "catalog_id" bigint,
  "order" bigint
);
CREATE TABLE document_to_tags (
  id bigint,
  "document_id" bigint,
  "tag_id" bigint,
  "order" bigint
);
CREATE TABLE catalog_to_tags (
  id bigint,
  "catalog_id" bigint,
  "tag_id" bigint,
  "order" bigint
);
CREATE TABLE workpod_to_tags (
  id bigint,
  "workpod_id" bigint,
  "tag_id" bigint,
  "order" bigint
);
CREATE TABLE document_to_workpods (
  id bigint,
  "workpod_id" bigint,
  "document_id" bigint,
  "order" bigint
);
CREATE TABLE workpod_to_workspaces (
  id bigint,
  "workspace_id" bigint,
  "workpod_id" bigint,
  "order" bigint,
  "workpod_size" text,
  "document_limit" text,
  "color" text
);
CREATE TABLE user_dashboards (
  id bigint,
  "pin_link_order" bigint,
  "pin_link_visible" boolean,
  "pin_note_order" bigint,
  "pin_note_visible" boolean,
  "pin_catalog_order" bigint,
  "pin_catalog_visible" boolean,
  "pin_workspace_order" bigint,
  "pin_workspace_visible" boolean,
  "pin_workpod_order" bigint,
  "pin_workpod_visible" boolean,
  user_id bigint
);
CREATE TABLE attachments (
  id bigint,
  "domain" text,
  "extension" text,
  user_id bigint,
  attachment_binary_id bigint,
  attachment_type text
);
