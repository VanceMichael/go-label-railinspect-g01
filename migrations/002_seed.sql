INSERT INTO tenants(id,name,active,created_at) VALUES('tenant-demo','Rail Inspection Demonstration Authority',true,now()) ON CONFLICT DO NOTHING;
