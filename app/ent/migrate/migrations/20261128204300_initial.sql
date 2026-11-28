-- Create "api_keys" table
CREATE TABLE `api_keys` (`id` integer NOT NULL PRIMARY KEY AUTOINCREMENT, `uuid` uuid NOT NULL, `name` text NOT NULL, `kind` text NOT NULL DEFAULT ('standard'), `token_hash` text NOT NULL, `token_prefix` text NOT NULL, `scopes` json NOT NULL, `status` text NOT NULL DEFAULT ('active'), `expires_at` datetime NULL, `last_used_at` datetime NULL, `last_used_ip` text NULL, `revoked_at` datetime NULL, `created_at` datetime NOT NULL, `user_id` integer NOT NULL, CONSTRAINT `api_keys_users_api_keys` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE NO ACTION);
-- Create index "api_keys_uuid_key" to table: "api_keys"
CREATE UNIQUE INDEX `api_keys_uuid_key` ON `api_keys` (`uuid`);
-- Create index "api_keys_token_hash_key" to table: "api_keys"
CREATE UNIQUE INDEX `api_keys_token_hash_key` ON `api_keys` (`token_hash`);
-- Create index "apikey_token_prefix" to table: "api_keys"
CREATE INDEX `apikey_token_prefix` ON `api_keys` (`token_prefix`);
-- Create index "apikey_user_id_status" to table: "api_keys"
CREATE INDEX `apikey_user_id_status` ON `api_keys` (`user_id`, `status`);
-- Create index "apikey_expires_at" to table: "api_keys"
CREATE INDEX `apikey_expires_at` ON `api_keys` (`expires_at`);
-- Create "attachments" table
CREATE TABLE `attachments` (`id` integer NOT NULL PRIMARY KEY AUTOINCREMENT, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `uuid` uuid NOT NULL, `attachment_type` text NOT NULL, `domain` text NULL, `name` text NOT NULL, `extension` text NOT NULL, `content_type` text NOT NULL, `size` integer NOT NULL, `attachment_binary_id` integer NOT NULL, `user_id` integer NULL, CONSTRAINT `attachments_attachment_binaries_attachments` FOREIGN KEY (`attachment_binary_id`) REFERENCES `attachment_binaries` (`id`) ON DELETE CASCADE, CONSTRAINT `attachments_users_attachments` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE SET NULL);
-- Create index "attachments_uuid_key" to table: "attachments"
CREATE UNIQUE INDEX `attachments_uuid_key` ON `attachments` (`uuid`);
-- Create index "attachment_attachment_type_domain" to table: "attachments"
CREATE INDEX `attachment_attachment_type_domain` ON `attachments` (`attachment_type`, `domain`);
-- Create index "attachment_user_id" to table: "attachments"
CREATE INDEX `attachment_user_id` ON `attachments` (`user_id`);
-- Create "attachment_binaries" table
CREATE TABLE `attachment_binaries` (`id` integer NOT NULL PRIMARY KEY AUTOINCREMENT, `binary_content` blob NOT NULL);
-- Create "catalogs" table
CREATE TABLE `catalogs` (`id` integer NOT NULL PRIMARY KEY AUTOINCREMENT, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `uuid` uuid NOT NULL, `level` integer NOT NULL DEFAULT (0), `catalog_state` text NOT NULL DEFAULT ('active'), `catalog_source` text NOT NULL DEFAULT ('default'), `name` text NOT NULL, `color` text NULL, `icon` text NULL, `order` integer NOT NULL DEFAULT (0), `deleted_at` datetime NULL, `parent_catalog_id` integer NULL, `user_id` integer NOT NULL, CONSTRAINT `catalogs_catalogs_children` FOREIGN KEY (`parent_catalog_id`) REFERENCES `catalogs` (`id`) ON DELETE SET NULL, CONSTRAINT `catalogs_users_catalogs` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE NO ACTION);
-- Create index "catalogs_uuid_key" to table: "catalogs"
CREATE UNIQUE INDEX `catalogs_uuid_key` ON `catalogs` (`uuid`);
-- Create index "catalog_user_id_parent_catalog_id" to table: "catalogs"
CREATE INDEX `catalog_user_id_parent_catalog_id` ON `catalogs` (`user_id`, `parent_catalog_id`);
-- Create index "catalog_user_id_level" to table: "catalogs"
CREATE INDEX `catalog_user_id_level` ON `catalogs` (`user_id`, `level`);
-- Create index "catalog_user_id_order" to table: "catalogs"
CREATE INDEX `catalog_user_id_order` ON `catalogs` (`user_id`, `order`);
-- Create index "catalog_user_id_name" to table: "catalogs"
CREATE INDEX `catalog_user_id_name` ON `catalogs` (`user_id`, `name`);
-- Create index "catalog_catalog_state_deleted_at" to table: "catalogs"
CREATE INDEX `catalog_catalog_state_deleted_at` ON `catalogs` (`catalog_state`, `deleted_at`);
-- Create "catalog_to_tags" table
CREATE TABLE `catalog_to_tags` (`id` integer NOT NULL PRIMARY KEY AUTOINCREMENT, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `order` integer NOT NULL DEFAULT (0), `catalog_id` integer NOT NULL, `tag_id` integer NOT NULL, CONSTRAINT `catalog_to_tags_catalogs_tag_links` FOREIGN KEY (`catalog_id`) REFERENCES `catalogs` (`id`) ON DELETE CASCADE, CONSTRAINT `catalog_to_tags_tags_catalog_links` FOREIGN KEY (`tag_id`) REFERENCES `tags` (`id`) ON DELETE CASCADE);
-- Create index "catalogtotag_catalog_id_tag_id" to table: "catalog_to_tags"
CREATE UNIQUE INDEX `catalogtotag_catalog_id_tag_id` ON `catalog_to_tags` (`catalog_id`, `tag_id`);
-- Create index "catalogtotag_tag_id_order" to table: "catalog_to_tags"
CREATE INDEX `catalogtotag_tag_id_order` ON `catalog_to_tags` (`tag_id`, `order`);
-- Create index "catalogtotag_tag_id_catalog_id" to table: "catalog_to_tags"
CREATE INDEX `catalogtotag_tag_id_catalog_id` ON `catalog_to_tags` (`tag_id`, `catalog_id`);
-- Create "documents" table
CREATE TABLE `documents` (`id` integer NOT NULL PRIMARY KEY AUTOINCREMENT, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `uuid` uuid NOT NULL, `document_type` text NOT NULL, `document_state` text NOT NULL DEFAULT ('active'), `document_source` text NOT NULL DEFAULT ('default'), `url` text NULL, `domain` text NULL, `header` text NULL, `title` text NULL, `description` text NULL, `content` text NULL, `version` integer NOT NULL DEFAULT (1), `is_trusted` bool NOT NULL DEFAULT (false), `has_document_changed` bool NOT NULL DEFAULT (false), `order` integer NULL, `last_security_check_at` datetime NULL, `last_used_at` datetime NULL, `deleted_at` datetime NULL, `user_id` integer NOT NULL, CONSTRAINT `documents_users_documents` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE NO ACTION);
-- Create index "documents_uuid_key" to table: "documents"
CREATE UNIQUE INDEX `documents_uuid_key` ON `documents` (`uuid`);
-- Create index "document_user_id_document_type_document_state_created_at" to table: "documents"
CREATE INDEX `document_user_id_document_type_document_state_created_at` ON `documents` (`user_id`, `document_type`, `document_state`, `created_at`);
-- Create index "document_user_id_url" to table: "documents"
CREATE INDEX `document_user_id_url` ON `documents` (`user_id`, `url`);
-- Create index "document_user_id_last_used_at" to table: "documents"
CREATE INDEX `document_user_id_last_used_at` ON `documents` (`user_id`, `last_used_at`);
-- Create index "document_user_id_order" to table: "documents"
CREATE INDEX `document_user_id_order` ON `documents` (`user_id`, `order`);
-- Create index "document_document_type_document_state_last_security_check_at" to table: "documents"
CREATE INDEX `document_document_type_document_state_last_security_check_at` ON `documents` (`document_type`, `document_state`, `last_security_check_at`);
-- Create index "document_document_state_deleted_at" to table: "documents"
CREATE INDEX `document_document_state_deleted_at` ON `documents` (`document_state`, `deleted_at`);
-- Create "document_to_catalogs" table
CREATE TABLE `document_to_catalogs` (`id` integer NOT NULL PRIMARY KEY AUTOINCREMENT, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `uuid` uuid NOT NULL, `order` integer NOT NULL DEFAULT (0), `catalog_id` integer NOT NULL, `document_id` integer NOT NULL, CONSTRAINT `document_to_catalogs_catalogs_document_links` FOREIGN KEY (`catalog_id`) REFERENCES `catalogs` (`id`) ON DELETE CASCADE, CONSTRAINT `document_to_catalogs_documents_catalog_links` FOREIGN KEY (`document_id`) REFERENCES `documents` (`id`) ON DELETE CASCADE);
-- Create index "document_to_catalogs_uuid_key" to table: "document_to_catalogs"
CREATE UNIQUE INDEX `document_to_catalogs_uuid_key` ON `document_to_catalogs` (`uuid`);
-- Create index "documenttocatalog_document_id_catalog_id" to table: "document_to_catalogs"
CREATE UNIQUE INDEX `documenttocatalog_document_id_catalog_id` ON `document_to_catalogs` (`document_id`, `catalog_id`);
-- Create index "documenttocatalog_catalog_id_order" to table: "document_to_catalogs"
CREATE INDEX `documenttocatalog_catalog_id_order` ON `document_to_catalogs` (`catalog_id`, `order`);
-- Create "document_to_tags" table
CREATE TABLE `document_to_tags` (`id` integer NOT NULL PRIMARY KEY AUTOINCREMENT, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `uuid` uuid NOT NULL, `order` integer NOT NULL DEFAULT (0), `document_id` integer NOT NULL, `tag_id` integer NOT NULL, CONSTRAINT `document_to_tags_documents_tag_links` FOREIGN KEY (`document_id`) REFERENCES `documents` (`id`) ON DELETE CASCADE, CONSTRAINT `document_to_tags_tags_document_links` FOREIGN KEY (`tag_id`) REFERENCES `tags` (`id`) ON DELETE CASCADE);
-- Create index "document_to_tags_uuid_key" to table: "document_to_tags"
CREATE UNIQUE INDEX `document_to_tags_uuid_key` ON `document_to_tags` (`uuid`);
-- Create index "documenttotag_document_id_tag_id" to table: "document_to_tags"
CREATE UNIQUE INDEX `documenttotag_document_id_tag_id` ON `document_to_tags` (`document_id`, `tag_id`);
-- Create index "documenttotag_tag_id_order" to table: "document_to_tags"
CREATE INDEX `documenttotag_tag_id_order` ON `document_to_tags` (`tag_id`, `order`);
-- Create index "documenttotag_tag_id_document_id" to table: "document_to_tags"
CREATE INDEX `documenttotag_tag_id_document_id` ON `document_to_tags` (`tag_id`, `document_id`);
-- Create "document_to_workpods" table
CREATE TABLE `document_to_workpods` (`id` integer NOT NULL PRIMARY KEY AUTOINCREMENT, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `uuid` uuid NOT NULL, `order` integer NOT NULL DEFAULT (0), `document_id` integer NOT NULL, `workpod_id` integer NOT NULL, CONSTRAINT `document_to_workpods_documents_workpod_links` FOREIGN KEY (`document_id`) REFERENCES `documents` (`id`) ON DELETE CASCADE, CONSTRAINT `document_to_workpods_workpods_document_links` FOREIGN KEY (`workpod_id`) REFERENCES `workpods` (`id`) ON DELETE CASCADE);
-- Create index "document_to_workpods_uuid_key" to table: "document_to_workpods"
CREATE UNIQUE INDEX `document_to_workpods_uuid_key` ON `document_to_workpods` (`uuid`);
-- Create index "documenttoworkpod_document_id_workpod_id" to table: "document_to_workpods"
CREATE INDEX `documenttoworkpod_document_id_workpod_id` ON `document_to_workpods` (`document_id`, `workpod_id`);
-- Create index "documenttoworkpod_workpod_id_order" to table: "document_to_workpods"
CREATE INDEX `documenttoworkpod_workpod_id_order` ON `document_to_workpods` (`workpod_id`, `order`);
-- Create "pins" table
CREATE TABLE `pins` (`id` integer NOT NULL PRIMARY KEY AUTOINCREMENT, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `uuid` uuid NOT NULL, `pin_type` text NOT NULL, `pin_target` text NOT NULL DEFAULT ('dashboard'), `object_id` integer NOT NULL, `user_id` integer NOT NULL, CONSTRAINT `pins_users_pins` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE NO ACTION);
-- Create index "pins_uuid_key" to table: "pins"
CREATE UNIQUE INDEX `pins_uuid_key` ON `pins` (`uuid`);
-- Create index "pin_user_id_pin_type_pin_target_object_id" to table: "pins"
CREATE UNIQUE INDEX `pin_user_id_pin_type_pin_target_object_id` ON `pins` (`user_id`, `pin_type`, `pin_target`, `object_id`);
-- Create index "pin_user_id_pin_type_pin_target_created_at" to table: "pins"
CREATE INDEX `pin_user_id_pin_type_pin_target_created_at` ON `pins` (`user_id`, `pin_type`, `pin_target`, `created_at`);
-- Create "recovery_codes" table
CREATE TABLE `recovery_codes` (`id` integer NOT NULL PRIMARY KEY AUTOINCREMENT, `code_hash` text NOT NULL, `used_at` datetime NULL, `created_at` datetime NOT NULL, `user_id` integer NOT NULL, CONSTRAINT `recovery_codes_users_recovery_codes` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE NO ACTION);
-- Create index "recoverycode_user_id_used_at" to table: "recovery_codes"
CREATE INDEX `recoverycode_user_id_used_at` ON `recovery_codes` (`user_id`, `used_at`);
-- Create "rules" table
CREATE TABLE `rules` (`id` integer NOT NULL PRIMARY KEY AUTOINCREMENT, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `uuid` uuid NOT NULL, `rule_type` text NOT NULL, `object_id` integer NOT NULL, `match_type` text NOT NULL DEFAULT ('domain'), `match_pattern` text NOT NULL, `is_active` bool NOT NULL DEFAULT (true), `user_id` integer NOT NULL, CONSTRAINT `rules_users_rules` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE NO ACTION);
-- Create index "rules_uuid_key" to table: "rules"
CREATE UNIQUE INDEX `rules_uuid_key` ON `rules` (`uuid`);
-- Create index "rule_user_id_is_active_created_at" to table: "rules"
CREATE INDEX `rule_user_id_is_active_created_at` ON `rules` (`user_id`, `is_active`, `created_at`);
-- Create index "rule_user_id_rule_type_object_id_is_active" to table: "rules"
CREATE INDEX `rule_user_id_rule_type_object_id_is_active` ON `rules` (`user_id`, `rule_type`, `object_id`, `is_active`);
-- Create index "rule_user_id_match_type_is_active" to table: "rules"
CREATE INDEX `rule_user_id_match_type_is_active` ON `rules` (`user_id`, `match_type`, `is_active`);
-- Create "sessions" table
CREATE TABLE `sessions` (`id` integer NOT NULL PRIMARY KEY AUTOINCREMENT, `token_hash` text NOT NULL, `data` blob NULL, `created_at` datetime NOT NULL, `last_used_at` datetime NOT NULL, `last_sign_in_at` datetime NULL, `user_id` integer NULL, CONSTRAINT `sessions_users_sessions` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE SET NULL);
-- Create index "sessions_token_hash_key" to table: "sessions"
CREATE UNIQUE INDEX `sessions_token_hash_key` ON `sessions` (`token_hash`);
-- Create index "session_user_id" to table: "sessions"
CREATE INDEX `session_user_id` ON `sessions` (`user_id`);
-- Create index "session_last_used_at" to table: "sessions"
CREATE INDEX `session_last_used_at` ON `sessions` (`last_used_at`);
-- Create "tags" table
CREATE TABLE `tags` (`id` integer NOT NULL PRIMARY KEY AUTOINCREMENT, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `uuid` uuid NOT NULL, `tag_source` text NOT NULL DEFAULT ('default'), `name` text NOT NULL, `description` text NULL, `color` text NOT NULL DEFAULT ('gray'), `icon` text NULL, `order` integer NOT NULL DEFAULT (0), `user_id` integer NOT NULL, CONSTRAINT `tags_users_tags` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE NO ACTION);
-- Create index "tags_uuid_key" to table: "tags"
CREATE UNIQUE INDEX `tags_uuid_key` ON `tags` (`uuid`);
-- Create index "tag_user_id_order" to table: "tags"
CREATE INDEX `tag_user_id_order` ON `tags` (`user_id`, `order`);
-- Create index "tag_user_id_name" to table: "tags"
CREATE INDEX `tag_user_id_name` ON `tags` (`user_id`, `name`);
-- Create "trusted_domains" table
CREATE TABLE `trusted_domains` (`id` integer NOT NULL PRIMARY KEY AUTOINCREMENT, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `uuid` uuid NOT NULL, `domain` text NOT NULL, `source` text NOT NULL DEFAULT ('manual'), `trust_level` text NOT NULL DEFAULT ('verified'), `domain_state` text NOT NULL DEFAULT ('active'), `last_verified_at` datetime NULL);
-- Create index "trusted_domains_uuid_key" to table: "trusted_domains"
CREATE UNIQUE INDEX `trusted_domains_uuid_key` ON `trusted_domains` (`uuid`);
-- Create index "trusted_domains_domain_key" to table: "trusted_domains"
CREATE UNIQUE INDEX `trusted_domains_domain_key` ON `trusted_domains` (`domain`);
-- Create index "trusteddomain_domain_state" to table: "trusted_domains"
CREATE INDEX `trusteddomain_domain_state` ON `trusted_domains` (`domain_state`);
-- Create "users" table
CREATE TABLE `users` (`id` integer NOT NULL PRIMARY KEY AUTOINCREMENT, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `uuid` uuid NOT NULL, `name` text NULL, `email` text NOT NULL, `password` text NULL, `user_role` text NOT NULL DEFAULT ('user'), `is_active` bool NOT NULL DEFAULT (true), `must_change_password` bool NOT NULL DEFAULT (false), `failed_sign_ins` integer NOT NULL DEFAULT (0), `last_failed_sign_in_at` datetime NULL, `second_factor_secret` blob NULL, `second_factor_confirmed_at` datetime NULL, `is_first_login` bool NOT NULL DEFAULT (true), `is_using_extension` bool NOT NULL DEFAULT (false), `last_login` datetime NULL, `scheduled_deletion_at` datetime NULL, `deactivated_at` datetime NULL);
-- Create index "users_uuid_key" to table: "users"
CREATE UNIQUE INDEX `users_uuid_key` ON `users` (`uuid`);
-- Create index "users_email_key" to table: "users"
CREATE UNIQUE INDEX `users_email_key` ON `users` (`email`);
-- Create index "user_is_active_scheduled_deletion_at" to table: "users"
CREATE INDEX `user_is_active_scheduled_deletion_at` ON `users` (`is_active`, `scheduled_deletion_at`);
-- Create index "user_is_active_deactivated_at" to table: "users"
CREATE INDEX `user_is_active_deactivated_at` ON `users` (`is_active`, `deactivated_at`);
-- Create "user_appearances" table
CREATE TABLE `user_appearances` (`id` integer NOT NULL PRIMARY KEY AUTOINCREMENT, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `mode` text NOT NULL DEFAULT ('system'), `theme` text NOT NULL DEFAULT ('Linkwy'), `accent_color` text NULL, `font_interface` text NULL, `font_text` text NULL, `font_monospace` text NULL, `font_size` integer NULL, `snippets` json NULL, `icon_pack` text NOT NULL DEFAULT ('linkwy'), `user_id` integer NOT NULL, CONSTRAINT `user_appearances_users_appearance` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE NO ACTION);
-- Create index "user_appearances_user_id_key" to table: "user_appearances"
CREATE UNIQUE INDEX `user_appearances_user_id_key` ON `user_appearances` (`user_id`);
-- Create "user_dashboards" table
CREATE TABLE `user_dashboards` (`id` integer NOT NULL PRIMARY KEY AUTOINCREMENT, `pin_link_order` integer NOT NULL DEFAULT (1), `pin_note_order` integer NOT NULL DEFAULT (2), `pin_catalog_order` integer NOT NULL DEFAULT (3), `pin_workspace_order` integer NOT NULL DEFAULT (4), `pin_workpod_order` integer NOT NULL DEFAULT (5), `pin_link_visible` bool NOT NULL DEFAULT (true), `pin_note_visible` bool NOT NULL DEFAULT (true), `pin_catalog_visible` bool NOT NULL DEFAULT (true), `pin_workspace_visible` bool NOT NULL DEFAULT (true), `pin_workpod_visible` bool NOT NULL DEFAULT (true), `user_id` integer NOT NULL, CONSTRAINT `user_dashboards_users_dashboard` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE NO ACTION);
-- Create index "user_dashboards_user_id_key" to table: "user_dashboards"
CREATE UNIQUE INDEX `user_dashboards_user_id_key` ON `user_dashboards` (`user_id`);
-- Create "user_settings" table
CREATE TABLE `user_settings` (`id` integer NOT NULL PRIMARY KEY AUTOINCREMENT, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `safe_browsing_key` blob NULL, `use_icon_service` bool NOT NULL DEFAULT (false), `check_updates` bool NOT NULL DEFAULT (false), `backup_dir` text NULL, `start_at_login` bool NOT NULL DEFAULT (false), `user_id` integer NOT NULL, CONSTRAINT `user_settings_users_setting` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE NO ACTION);
-- Create index "user_settings_user_id_key" to table: "user_settings"
CREATE UNIQUE INDEX `user_settings_user_id_key` ON `user_settings` (`user_id`);
-- Create "workpods" table
CREATE TABLE `workpods` (`id` integer NOT NULL PRIMARY KEY AUTOINCREMENT, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `uuid` uuid NOT NULL, `workpod_state` text NOT NULL DEFAULT ('active'), `workpod_source` text NOT NULL DEFAULT ('default'), `name` text NULL, `color` text NULL, `icon` text NULL, `last_document_change_at` datetime NULL, `deleted_at` datetime NULL, `user_id` integer NOT NULL, CONSTRAINT `workpods_users_workpods` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE NO ACTION);
-- Create index "workpods_uuid_key" to table: "workpods"
CREATE UNIQUE INDEX `workpods_uuid_key` ON `workpods` (`uuid`);
-- Create index "workpod_user_id_name" to table: "workpods"
CREATE INDEX `workpod_user_id_name` ON `workpods` (`user_id`, `name`);
-- Create index "workpod_user_id_workpod_state" to table: "workpods"
CREATE INDEX `workpod_user_id_workpod_state` ON `workpods` (`user_id`, `workpod_state`);
-- Create index "workpod_workpod_state_deleted_at" to table: "workpods"
CREATE INDEX `workpod_workpod_state_deleted_at` ON `workpods` (`workpod_state`, `deleted_at`);
-- Create "workpod_to_tags" table
CREATE TABLE `workpod_to_tags` (`id` integer NOT NULL PRIMARY KEY AUTOINCREMENT, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `uuid` uuid NOT NULL, `order` integer NOT NULL DEFAULT (0), `tag_id` integer NOT NULL, `workpod_id` integer NOT NULL, CONSTRAINT `workpod_to_tags_tags_workpod_links` FOREIGN KEY (`tag_id`) REFERENCES `tags` (`id`) ON DELETE CASCADE, CONSTRAINT `workpod_to_tags_workpods_tag_links` FOREIGN KEY (`workpod_id`) REFERENCES `workpods` (`id`) ON DELETE CASCADE);
-- Create index "workpod_to_tags_uuid_key" to table: "workpod_to_tags"
CREATE UNIQUE INDEX `workpod_to_tags_uuid_key` ON `workpod_to_tags` (`uuid`);
-- Create index "workpodtotag_workpod_id_tag_id" to table: "workpod_to_tags"
CREATE UNIQUE INDEX `workpodtotag_workpod_id_tag_id` ON `workpod_to_tags` (`workpod_id`, `tag_id`);
-- Create index "workpodtotag_tag_id_order" to table: "workpod_to_tags"
CREATE INDEX `workpodtotag_tag_id_order` ON `workpod_to_tags` (`tag_id`, `order`);
-- Create index "workpodtotag_tag_id_workpod_id" to table: "workpod_to_tags"
CREATE INDEX `workpodtotag_tag_id_workpod_id` ON `workpod_to_tags` (`tag_id`, `workpod_id`);
-- Create "workpod_to_workspaces" table
CREATE TABLE `workpod_to_workspaces` (`id` integer NOT NULL PRIMARY KEY AUTOINCREMENT, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `workpod_size` text NOT NULL DEFAULT ('full'), `document_limit` text NOT NULL DEFAULT ('unlimited'), `color` text NULL, `order` integer NOT NULL DEFAULT (0), `workpod_id` integer NOT NULL, `workspace_id` integer NOT NULL, CONSTRAINT `workpod_to_workspaces_workpods_workspace_links` FOREIGN KEY (`workpod_id`) REFERENCES `workpods` (`id`) ON DELETE CASCADE, CONSTRAINT `workpod_to_workspaces_workspaces_workpod_links` FOREIGN KEY (`workspace_id`) REFERENCES `workspaces` (`id`) ON DELETE CASCADE);
-- Create index "workpodtoworkspace_workpod_id_workspace_id" to table: "workpod_to_workspaces"
CREATE UNIQUE INDEX `workpodtoworkspace_workpod_id_workspace_id` ON `workpod_to_workspaces` (`workpod_id`, `workspace_id`);
-- Create index "workpodtoworkspace_workspace_id_order" to table: "workpod_to_workspaces"
CREATE INDEX `workpodtoworkspace_workspace_id_order` ON `workpod_to_workspaces` (`workspace_id`, `order`);
-- Create index "workpodtoworkspace_workpod_id_order" to table: "workpod_to_workspaces"
CREATE INDEX `workpodtoworkspace_workpod_id_order` ON `workpod_to_workspaces` (`workpod_id`, `order`);
-- Create "workspaces" table
CREATE TABLE `workspaces` (`id` integer NOT NULL PRIMARY KEY AUTOINCREMENT, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `uuid` uuid NOT NULL, `workspace_state` text NOT NULL DEFAULT ('active'), `workspace_source` text NOT NULL DEFAULT ('default'), `name` text NULL, `color` text NULL, `icon` text NULL, `order` integer NULL, `deleted_at` datetime NULL, `user_id` integer NOT NULL, CONSTRAINT `workspaces_users_workspaces` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE NO ACTION);
-- Create index "workspaces_uuid_key" to table: "workspaces"
CREATE UNIQUE INDEX `workspaces_uuid_key` ON `workspaces` (`uuid`);
-- Create index "workspace_user_id_workspace_state" to table: "workspaces"
CREATE INDEX `workspace_user_id_workspace_state` ON `workspaces` (`user_id`, `workspace_state`);
-- Create index "workspace_user_id_order" to table: "workspaces"
CREATE INDEX `workspace_user_id_order` ON `workspaces` (`user_id`, `order`);
-- Create index "workspace_workspace_state_deleted_at" to table: "workspaces"
CREATE INDEX `workspace_workspace_state_deleted_at` ON `workspaces` (`workspace_state`, `deleted_at`);

-- ---------------------------------------------------------------------------------------------------------------
-- Written by hand from here on: the full-text index, which Ent does not own.
--
-- One FTS5 table holds what search reads: a link's and a note's title, description, address, site, first heading
-- and text, and the names of catalogs and workpods. Its three-letter index finds any part of a word. The three
-- kinds share the table, so a row's number is the object's number times 4, plus 1 for a document, 2 for a catalog
-- and 3 for a workpod: a trigger then reaches an object's row at once, with no search for it. An object in the
-- Trash has no row, and a header inside a workpod never has one.
-- ---------------------------------------------------------------------------------------------------------------

-- Create "search" table
CREATE VIRTUAL TABLE `search` USING fts5 (`title`, `description`, `url`, `domain`, `header`, `content`, `kind` UNINDEXED, `object_id` UNINDEXED, `user_id` UNINDEXED, tokenize = 'trigram');

-- Create trigger "documents_search_insert"
CREATE TRIGGER `documents_search_insert` AFTER INSERT ON `documents` WHEN NEW.`document_type` IN ('link', 'note') AND NEW.`document_state` <> 'deleted' BEGIN
  INSERT INTO `search` (`rowid`, `title`, `description`, `url`, `domain`, `header`, `content`, `kind`, `object_id`, `user_id`) VALUES (NEW.`id` * 4 + 1, NEW.`title`, NEW.`description`, NEW.`url`, NEW.`domain`, NEW.`header`, NEW.`content`, 'document', NEW.`id`, NEW.`user_id`);
END;
-- Create trigger "documents_search_update"
CREATE TRIGGER `documents_search_update` AFTER UPDATE OF `title`, `description`, `url`, `domain`, `header`, `content`, `document_type`, `document_state` ON `documents` BEGIN
  DELETE FROM `search` WHERE `rowid` = OLD.`id` * 4 + 1;
  INSERT INTO `search` (`rowid`, `title`, `description`, `url`, `domain`, `header`, `content`, `kind`, `object_id`, `user_id`) SELECT NEW.`id` * 4 + 1, NEW.`title`, NEW.`description`, NEW.`url`, NEW.`domain`, NEW.`header`, NEW.`content`, 'document', NEW.`id`, NEW.`user_id` WHERE NEW.`document_type` IN ('link', 'note') AND NEW.`document_state` <> 'deleted';
END;
-- Create trigger "documents_search_delete"
CREATE TRIGGER `documents_search_delete` AFTER DELETE ON `documents` BEGIN
  DELETE FROM `search` WHERE `rowid` = OLD.`id` * 4 + 1;
END;

-- Create trigger "catalogs_search_insert"
CREATE TRIGGER `catalogs_search_insert` AFTER INSERT ON `catalogs` WHEN NEW.`catalog_state` <> 'deleted' BEGIN
  INSERT INTO `search` (`rowid`, `title`, `kind`, `object_id`, `user_id`) VALUES (NEW.`id` * 4 + 2, NEW.`name`, 'catalog', NEW.`id`, NEW.`user_id`);
END;
-- Create trigger "catalogs_search_update"
CREATE TRIGGER `catalogs_search_update` AFTER UPDATE OF `name`, `catalog_state` ON `catalogs` BEGIN
  DELETE FROM `search` WHERE `rowid` = OLD.`id` * 4 + 2;
  INSERT INTO `search` (`rowid`, `title`, `kind`, `object_id`, `user_id`) SELECT NEW.`id` * 4 + 2, NEW.`name`, 'catalog', NEW.`id`, NEW.`user_id` WHERE NEW.`catalog_state` <> 'deleted';
END;
-- Create trigger "catalogs_search_delete"
CREATE TRIGGER `catalogs_search_delete` AFTER DELETE ON `catalogs` BEGIN
  DELETE FROM `search` WHERE `rowid` = OLD.`id` * 4 + 2;
END;

-- Create trigger "workpods_search_insert"
CREATE TRIGGER `workpods_search_insert` AFTER INSERT ON `workpods` WHEN NEW.`workpod_state` <> 'deleted' BEGIN
  INSERT INTO `search` (`rowid`, `title`, `kind`, `object_id`, `user_id`) VALUES (NEW.`id` * 4 + 3, NEW.`name`, 'workpod', NEW.`id`, NEW.`user_id`);
END;
-- Create trigger "workpods_search_update"
CREATE TRIGGER `workpods_search_update` AFTER UPDATE OF `name`, `workpod_state` ON `workpods` BEGIN
  DELETE FROM `search` WHERE `rowid` = OLD.`id` * 4 + 3;
  INSERT INTO `search` (`rowid`, `title`, `kind`, `object_id`, `user_id`) SELECT NEW.`id` * 4 + 3, NEW.`name`, 'workpod', NEW.`id`, NEW.`user_id` WHERE NEW.`workpod_state` <> 'deleted';
END;
-- Create trigger "workpods_search_delete"
CREATE TRIGGER `workpods_search_delete` AFTER DELETE ON `workpods` BEGIN
  DELETE FROM `search` WHERE `rowid` = OLD.`id` * 4 + 3;
END;
