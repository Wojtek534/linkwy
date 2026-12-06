INSERT INTO users VALUES (1,'iris@example.test'),(2,'fern@example.test');
INSERT INTO documents (id, uuid, user_id, document_type, document_state, document_source, url, title, header, description, content, has_document_changed, "order", created_at, updated_at, last_used_at)
SELECT id, lpad(id::text,32,'0')::uuid, owner, kind, state, source, address, title, 'Canopy', 'Field journal', body, true, id, '2026-03-01', '2026-03-02','2026-03-03'
FROM (VALUES
 (1,1,'link','processing','share_token','https://iris.example/test','Iris beds',''),
 (2,1,'note','active','default','','Root journal','<p>A <strong>seed</strong>.</p>'),
 (3,1,'header','active','default','','Spring',''),
 (4,1,'link','deleted','default','https://gone.example/gone','Old bed',''),
 (5,1,'header','active','default','','Unfiled',''),
 (6,1,'note','deleted','default','','Old journal',''),
 (7,2,'link','active','default','https://fern.example/','Second account',''),
 (8,1,'link','active','default','https://shared.example/','Shared site','')
) AS fixture(id,owner,kind,state,source,address,title,body);

UPDATE documents SET domain = CASE id
  WHEN 1 THEN 'iris.example' WHEN 2 THEN 'note.example' WHEN 4 THEN 'gone.example'
  WHEN 7 THEN 'fern.example' WHEN 8 THEN 'shared.example' END;

INSERT INTO catalogs
SELECT id,lpad(id::text,32,'0')::uuid,parent,name,'blue',id,state,'default','2026-03-01','2026-03-02',owner
FROM (VALUES (10,NULL::int,'Garden','active',1),(11,10,'Bulbs','active',1),(12,10,'Retired','deleted',1),(13,12,'Old bulbs','active',1),(14,NULL,'Other','active',2)) AS fixture(id,parent,name,state,owner);
INSERT INTO tags VALUES
(20,'00000000-0000-0000-0000-000000000020','Blue','Leaf color','blue',4,'default','2026-03-01','2026-03-02',1),
(21,'00000000-0000-0000-0000-000000000021','Other','Second account','teal',1,'default','2026-03-01','2026-03-02',2);
INSERT INTO rules
SELECT id,lpad(id::text,32,'0')::uuid,kind,target,'domain','iris.example',true,'2026-03-01','2026-03-02',owner
FROM (VALUES (30,'catalog',11,1),(31,'tag',20,1),(32,'catalog',13,1),(33,'tag',21,2)) AS fixture(id,kind,target,owner);
INSERT INTO workpods
SELECT id,lpad(id::text,32,'0')::uuid,'Sketches',state,'snapshot','2026-03-01','2026-03-02','2026-03-03',owner
FROM (VALUES (40,'active',1),(41,'deleted',1),(42,'active',2)) AS fixture(id,state,owner);
INSERT INTO workspaces
SELECT id,lpad(id::text,32,'0')::uuid,'Greenhouse','blue',3,state,'default','2026-03-01','2026-03-02',owner
FROM (VALUES (50,'active',1),(51,'deleted',1),(52,'active',2)) AS fixture(id,state,owner);
INSERT INTO pins
SELECT id,lpad(id::text,32,'0')::uuid,kind,'dashboard',target,'2026-03-01',owner
FROM (VALUES (60,'link',1,1),(61,'note',6,1),(62,'workpod',99,1),(63,'link',7,2)) AS fixture(id,kind,target,owner);
INSERT INTO document_to_catalogs VALUES (1,1,11,7),(2,2,10,3),(3,1,13,5),(4,7,14,2),(5,1,14,1);
INSERT INTO document_to_tags VALUES (1,1,20,6),(2,2,20,5),(3,7,21,0),(4,1,21,0);
INSERT INTO catalog_to_tags VALUES (1,11,20,4),(2,14,21,0);
INSERT INTO workpod_to_tags VALUES (1,40,20,3),(2,42,21,0);
INSERT INTO document_to_workpods VALUES (1,40,2,4),(2,40,1,3),(3,40,3,2),(4,40,4,1),(5,42,7,1),(6,41,5,0);
INSERT INTO workpod_to_workspaces VALUES (1,50,40,6,'1_2','5','blue'),(2,50,41,2,'full','unlimited',''),(3,52,42,0,'full','unlimited','');
INSERT INTO user_dashboards VALUES (1,3,true,2,false,4,true,5,false,1,true,1),(2,1,false,2,false,3,false,4,false,5,false,2);
INSERT INTO attachment_binaries VALUES (1,decode('89504e470d0a1a0a','hex')),(2,decode(repeat('00',262145),'hex'));
INSERT INTO attachments VALUES (1,'iris.example','png',1,1,'favicon'),(2,'iris.example','png',1,1,'favicon'),(3,'missing.example','png',1,1,'favicon'),(4,'iris.example','svg',1,1,'favicon'),(5,'iris.example','png',1,2,'favicon'),(6,'fern.example','png',2,1,'favicon');

-- The private icon sorts first, so accepting its owner would expose its bytes.
INSERT INTO attachment_binaries VALUES (3,'shared-favicon'),(4,'private-favicon');
INSERT INTO attachments VALUES
(7,'shared.example','png',2,4,'favicon'),
(8,'shared.example','png',NULL,3,'favicon'),
(9,'shared.example','png',NULL,1,'favicon'),
(10,'gone.example','png',NULL,1,'favicon'),
(11,'fern.example','png',NULL,1,'favicon'),
(12,'note.example','png',NULL,1,'favicon');
