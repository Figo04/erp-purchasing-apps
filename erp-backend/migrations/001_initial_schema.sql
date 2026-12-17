  -- Enable UUID extension
  CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

  -- ============================================
  -- SECTION 1: MASTER DATA
  -- ============================================

  -- 1.1 Master Category (Hierarchical)
  CREATE TABLE IF NOT EXISTS master_category (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    parent_id UUID REFERENCES master_category(id),
    code VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
  );

  -- Insert main categories (1, 2, 3)
  INSERT INTO master_category (code, name, description, is_active) VALUES
    ('1', 'Material', 'Persediaan - Bahan Produksi', true),
    ('2', 'Asset', 'Fix Asset - Aset Tetap', true),
    ('3', 'Logistik', 'Bahan Penolong & Pendukung', true)
  ON CONFLICT (code) DO NOTHING;

  -- Insert Material sub-categories (1.x)
  INSERT INTO master_category (parent_id, code, name, description, is_active) VALUES
    ((SELECT id FROM master_category WHERE code = '1'), '1.1', 'Bahan Baku', 'Material utama produksi', true),
    ((SELECT id FROM master_category WHERE code = '1'), '1.2', 'Bahan Pembantu', 'Material pendukung produksi', true),
    ((SELECT id FROM master_category WHERE code = '1'), '1.3', 'Sub Material', 'Sub material produksi', true),
    ((SELECT id FROM master_category WHERE code = '1'), '1.4', 'Sub Cont', 'Subcontractor materials', true),
    ((SELECT id FROM master_category WHERE code = '1'), '1.5', 'Barang Jadi', 'Finished goods', true)
  ON CONFLICT (code) DO NOTHING;

  -- Insert Asset sub-categories (2.x)
  INSERT INTO master_category (parent_id, code, name, description, is_active) VALUES
    ((SELECT id FROM master_category WHERE code = '2'), '2.1', 'Bangunan', 'Gedung dan bangunan', true),
    ((SELECT id FROM master_category WHERE code = '2'), '2.2', 'Instalasi', 'Instalasi pabrik', true),
    ((SELECT id FROM master_category WHERE code = '2'), '2.3', 'Mesin', 'Mesin produksi', true),
    ((SELECT id FROM master_category WHERE code = '2'), '2.4', 'Mould', 'Cetakan produksi', true),
    ((SELECT id FROM master_category WHERE code = '2'), '2.5', 'Peralatan Mesin', 'Tools dan peralatan mesin', true),
    ((SELECT id FROM master_category WHERE code = '2'), '2.6', 'Peralatan Perlengkapan Pabrik', 'Equipment pabrik', true),
    ((SELECT id FROM master_category WHERE code = '2'), '2.7', 'Kendaraan', 'Kendaraan operasional', true),
    ((SELECT id FROM master_category WHERE code = '2'), '2.8', 'Peralatan Kantor', 'Office equipment', true),
    ((SELECT id FROM master_category WHERE code = '2'), '2.9', 'Inventaris Kantor', 'Office inventory', true)
  ON CONFLICT (code) DO NOTHING;

  -- Insert Logistik sub-categories (3.x, 4.x)
  INSERT INTO master_category (parent_id, code, name, description, is_active) VALUES
    ((SELECT id FROM master_category WHERE code = '3'), '3.0', 'Seragam', 'Uniform dan pakaian kerja', true),
    ((SELECT id FROM master_category WHERE code = '3'), '4.0', 'Alat Tulis & Cetakan', 'ATK dan bahan cetakan', true)
  ON CONFLICT (code) DO NOTHING;

  -- 1.2 Master Product
  CREATE TABLE IF NOT EXISTS master_product (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_code VARCHAR(100) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    category_id UUID NOT NULL REFERENCES master_category(id),
    unit VARCHAR(50) DEFAULT 'pcs',
    description TEXT,
    specifications TEXT,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
  );

  -- 1.3 Divisions (untuk PR numbering)
  CREATE TABLE IF NOT EXISTS divisions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    division_code VARCHAR(10) NOT NULL UNIQUE,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
  );

  -- Insert divisions
  INSERT INTO divisions (division_code, name, description, is_active) VALUES
    ('100', 'Motor', 'Divisi Motor', true),
    ('200', 'Injection', 'Divisi Injection', true),
    ('210', 'Injection Assy', 'Divisi Injection Assembly', true),
    ('300', 'Stamping', 'Divisi Stamping', true),
    ('500', 'PD', 'Divisi PD', true),
    ('600', 'Tooling', 'Divisi Tooling', true),
    ('700', 'Machining', 'Divisi Machining', true),
    ('800', 'Lumina', 'Divisi Lumina', true),
    ('810', 'LED', 'Divisi LED', true),
    ('820', 'Vibration', 'Divisi Vibration', true),
    ('900', 'Sales & Exim', 'Divisi Sales & Export Import', true),
    ('910', 'Administration', 'Divisi Accounting, HRD, System, Finance', true)
  ON CONFLICT (division_code) DO NOTHING;

  -- 1.4 Users
  CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    auth_id UUID NOT NULL UNIQUE,
    username VARCHAR(100) NOT NULL UNIQUE,
    email VARCHAR(255) NOT NULL UNIQUE,
    full_name VARCHAR(255),
    role VARCHAR(50) NOT NULL CHECK (role IN ('admin', 'purchasing', 'warehouse', 'finance', 'kadiv', 'user')),
    division_id UUID REFERENCES divisions(id),
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
  );

  -- 1.5 Suppliers
  CREATE TABLE IF NOT EXISTS suppliers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    supplier_code VARCHAR(100) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    contact_name VARCHAR(255),
    phone VARCHAR(50),
    email VARCHAR(255),
    address TEXT,
    auth_email VARCHAR(255) UNIQUE,
    can_login BOOLEAN DEFAULT false,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
  );

  -- ============================================
  -- SECTION 2: ASSESSMENT (Approval untuk master data baru)
  -- ============================================

  -- 2.1 Product Assessment
  CREATE TABLE IF NOT EXISTS product_assessment (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_name VARCHAR(255) NOT NULL,
    category_id UUID NOT NULL REFERENCES master_category(id),
    unit VARCHAR(50) DEFAULT 'pcs',
    description TEXT,
    specifications TEXT,
    requester_id UUID NOT NULL REFERENCES users(id),
    status VARCHAR(50) DEFAULT 'pending' CHECK (status IN ('pending', 'verified', 'approved', 'rejected')),
    verified_by UUID REFERENCES users(id),
    verified_at TIMESTAMPTZ,
    approved_by UUID REFERENCES users(id),
    approved_at TIMESTAMPTZ,
    rejection_reason TEXT,
    notes TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
  );

  -- 2.2 Supplier Assessment
  CREATE TABLE IF NOT EXISTS supplier_assessment (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    supplier_name VARCHAR(255) NOT NULL,
    contact_name VARCHAR(255),
    phone VARCHAR(50),
    email VARCHAR(255),
    address TEXT,
    requester_id UUID NOT NULL REFERENCES users(id),
    status VARCHAR(50) DEFAULT 'pending' CHECK (status IN ('pending', 'verified', 'approved', 'rejected')),
    verified_by UUID REFERENCES users(id),
    verified_at TIMESTAMPTZ,
    approved_by UUID REFERENCES users(id),
    approved_at TIMESTAMPTZ,
    rejection_reason TEXT,
    notes TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
  );

  -- ============================================
  -- SECTION 3: PURCHASE FLOW (PR → PO → Shipment → LPB)
  -- ============================================

  -- 3.1 Purchase Requisition (PR/SPP)
  CREATE TABLE IF NOT EXISTS purchase_requisition (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    pr_number VARCHAR(100) NOT NULL UNIQUE,
    division_id UUID NOT NULL REFERENCES divisions(id),
    processing_type VARCHAR(50) NOT NULL CHECK (processing_type IN ('material', 'aset', 'logistik')),
    requester_id UUID NOT NULL REFERENCES users(id),
    year INTEGER NOT NULL,
    status VARCHAR(50) DEFAULT 'draft' CHECK (status IN ('draft', 'pending', 'approved', 'rejected', 'closed')),
    approved_by UUID REFERENCES users(id),
    approved_at TIMESTAMPTZ,
    rejection_reason TEXT,
    notes TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
  );

  CREATE TABLE IF NOT EXISTS purchase_requisition_item (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    pr_id UUID NOT NULL REFERENCES purchase_requisition(id) ON DELETE CASCADE,
    product_id UUID REFERENCES master_product(id),
    item_name VARCHAR(255) NOT NULL,
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    unit VARCHAR(50) DEFAULT 'pcs',
    estimated_price NUMERIC,
    notes TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
  );

  -- 3.2 Purchase Order (PO)
  CREATE TABLE IF NOT EXISTS purchase_order (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    po_number VARCHAR(100) NOT NULL UNIQUE,
    supplier_id UUID NOT NULL REFERENCES suppliers(id),
    order_date TIMESTAMPTZ DEFAULT NOW(),
    expected_delivery_date TIMESTAMPTZ,
    total_amount NUMERIC NOT NULL DEFAULT 0,
    status VARCHAR(50) DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'received', 'cancelled')),
    shipment_status VARCHAR(50) DEFAULT 'not_shipped' CHECK (shipment_status IN ('not_shipped', 'partial_shipped', 'fully_shipped')),
    total_shipped INTEGER DEFAULT 0,
    created_by UUID NOT NULL REFERENCES users(id),
    approved_by UUID REFERENCES users(id),
    approved_at TIMESTAMPTZ,
    notes TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
  );

  -- PO-PR Mapping (many-to-many)
  CREATE TABLE IF NOT EXISTS po_pr_mapping (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    po_id UUID NOT NULL REFERENCES purchase_order(id) ON DELETE CASCADE,
    pr_id UUID NOT NULL REFERENCES purchase_requisition(id),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    CONSTRAINT unique_po_pr UNIQUE (po_id, pr_id)
  );

  CREATE TABLE IF NOT EXISTS purchase_order_item (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    po_id UUID NOT NULL REFERENCES purchase_order(id) ON DELETE CASCADE,
    product_id UUID REFERENCES master_product(id),
    item_name VARCHAR(255) NOT NULL,
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    unit VARCHAR(50) DEFAULT 'pcs',
    unit_price NUMERIC NOT NULL CHECK (unit_price >= 0),
    subtotal NUMERIC GENERATED ALWAYS AS (quantity * unit_price) STORED,
    created_at TIMESTAMPTZ DEFAULT NOW()
  );

  -- 3.3 Shipment (dengan QR Code)
  CREATE TABLE IF NOT EXISTS shipment (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    shipment_number VARCHAR(100) NOT NULL UNIQUE,
    po_id UUID NOT NULL REFERENCES purchase_order(id),
    supplier_id UUID NOT NULL REFERENCES suppliers(id),
    delivery_note_number VARCHAR(100) NOT NULL,
    shipment_date TIMESTAMPTZ DEFAULT NOW(),
    qr_code_data TEXT,
    status VARCHAR(50) DEFAULT 'pending' CHECK (status IN ('pending', 'received', 'partial')),
    notes TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
  );

  CREATE TABLE IF NOT EXISTS shipment_item (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    shipment_id UUID NOT NULL REFERENCES shipment(id) ON DELETE CASCADE,
    po_item_id UUID NOT NULL REFERENCES purchase_order_item(id),
    item_name VARCHAR(255) NOT NULL,
    quantity_shipped INTEGER NOT NULL CHECK (quantity_shipped > 0),
    unit VARCHAR(50) DEFAULT 'pcs',
    notes TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
  );

  -- 3.4 LPB (Laporan Penerimaan Barang)
  CREATE TABLE IF NOT EXISTS lpb (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    lpb_number VARCHAR(100) NOT NULL UNIQUE,
    po_id UUID NOT NULL REFERENCES purchase_order(id),
    shipment_id UUID REFERENCES shipment(id),
    receipt_date TIMESTAMPTZ DEFAULT NOW(),
    received_by UUID NOT NULL REFERENCES users(id),
    status VARCHAR(50) DEFAULT 'draft' CHECK (status IN ('draft', 'completed')),
    invoice_number VARCHAR(100),
    invoice_amount NUMERIC,
    payment_status VARCHAR(50) DEFAULT 'unpaid' CHECK (payment_status IN ('unpaid', 'pending', 'paid', 'partial')),
    payment_id UUID,
    notes TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
  );

  CREATE TABLE IF NOT EXISTS lpb_item (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    lpb_id UUID NOT NULL REFERENCES lpb(id) ON DELETE CASCADE,
    po_item_id UUID NOT NULL REFERENCES purchase_order_item(id),
    item_name VARCHAR(255) NOT NULL,
    quantity_ordered INTEGER NOT NULL,
    quantity_received INTEGER NOT NULL CHECK (quantity_received > 0),
    unit VARCHAR(50) DEFAULT 'pcs',
    notes TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
  );

  -- ============================================
  -- SECTION 4: WAREHOUSE & INVENTORY
  -- ============================================

  -- 4.1 Inventory (Material & Logistik)
  CREATE TABLE IF NOT EXISTS inventory (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id UUID NOT NULL REFERENCES master_product(id),
    po_item_id UUID REFERENCES purchase_order_item(id),
    item_name VARCHAR(255) NOT NULL,
    category_id UUID NOT NULL REFERENCES master_category(id),
    quantity INTEGER NOT NULL DEFAULT 0 CHECK (quantity >= 0),
    unit VARCHAR(50) DEFAULT 'pcs',
    location VARCHAR(255),
    status VARCHAR(50) DEFAULT 'available' CHECK (status IN ('available', 'reserved', 'damaged', 'disposed')),
    received_date TIMESTAMPTZ,
    notes TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
  );

  -- 4.2 Asset (Aset Tetap)
  CREATE TABLE IF NOT EXISTS asset (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    asset_code VARCHAR(100) NOT NULL UNIQUE,
    product_id UUID REFERENCES master_product(id),
    name VARCHAR(255) NOT NULL,
    category_id UUID REFERENCES master_category(id),
    category VARCHAR(50) CHECK (category IN ('consumable', 'loanable', 'saleable')),
    status VARCHAR(50) DEFAULT 'available' CHECK (status IN ('available', 'borrowed', 'disposed', 'maintenance')),
    quantity INTEGER DEFAULT 1 CHECK (quantity >= 0),
    purchase_price NUMERIC,
    assigned_to UUID REFERENCES users(id),
    assigned_date TIMESTAMPTZ,
    notes TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
  );

  -- 4.3 Inventory & Asset Transactions
  CREATE TABLE IF NOT EXISTS inventory_transaction (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    inventory_id UUID REFERENCES inventory(id) ON DELETE CASCADE,
    asset_id UUID REFERENCES asset(id) ON DELETE CASCADE,
    transaction_type VARCHAR(50) NOT NULL CHECK (transaction_type IN ('in', 'out', 'transfer', 'adjustment')),
    quantity INTEGER NOT NULL,
    from_location VARCHAR(255),
    to_location VARCHAR(255),
    reference_type VARCHAR(50),
    reference_id UUID,
    performed_by UUID NOT NULL REFERENCES users(id),
    notes TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    CONSTRAINT check_inventory_or_asset CHECK (
      (inventory_id IS NOT NULL AND asset_id IS NULL) OR 
      (inventory_id IS NULL AND asset_id IS NOT NULL)
    )
  );

  -- ============================================
  -- SECTION 5: PAYMENT
  -- ============================================

  CREATE TABLE IF NOT EXISTS payment (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    payment_number VARCHAR(100) NOT NULL UNIQUE,
    supplier_id UUID NOT NULL REFERENCES suppliers(id),
    amount NUMERIC NOT NULL CHECK (amount > 0),
    due_date TIMESTAMPTZ,
    payment_date TIMESTAMPTZ,
    status VARCHAR(50) DEFAULT 'pending' CHECK (status IN ('pending', 'scheduled', 'paid', 'failed', 'cancelled')),
    method VARCHAR(50) CHECK (method IN ('bank_transfer', 'cash', 'e_wallet', 'check')),
    reference_number VARCHAR(100),
    paid_by UUID REFERENCES users(id),
    verified_by UUID REFERENCES users(id),
    verified_at TIMESTAMPTZ,
    notes TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
  );

  -- Payment-LPB Mapping (many-to-many)
  CREATE TABLE IF NOT EXISTS payment_lpb_mapping (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    payment_id UUID NOT NULL REFERENCES payment(id) ON DELETE CASCADE,
    lpb_id UUID NOT NULL REFERENCES lpb(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    CONSTRAINT unique_payment_lpb UNIQUE (payment_id, lpb_id)
  );

  -- Add FK constraint untuk payment_id di lpb
  ALTER TABLE lpb ADD CONSTRAINT fk_lpb_payment FOREIGN KEY (payment_id) REFERENCES payment(id);

  -- ============================================
  -- SECTION 6: TRACKING & HISTORY
  -- ============================================

  -- 6.1 Document Tracking (Status pergerakan dokumen)
  CREATE TABLE IF NOT EXISTS document_tracking (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    pr_id UUID REFERENCES purchase_requisition(id),
    po_id UUID REFERENCES purchase_order(id),
    shipment_id UUID REFERENCES shipment(id),
    lpb_id UUID REFERENCES lpb(id),
    document_type VARCHAR(50) NOT NULL CHECK (document_type IN ('pr', 'po', 'shipment', 'lpb')),
    document_number VARCHAR(100) NOT NULL,
    current_status VARCHAR(50) NOT NULL,
    previous_status VARCHAR(50),
    changed_by UUID NOT NULL REFERENCES users(id),
    changed_at TIMESTAMPTZ DEFAULT NOW(),
    notes TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    CONSTRAINT check_document_ref CHECK (
      (pr_id IS NOT NULL AND po_id IS NULL AND shipment_id IS NULL AND lpb_id IS NULL) OR
      (pr_id IS NULL AND po_id IS NOT NULL AND shipment_id IS NULL AND lpb_id IS NULL) OR
      (pr_id IS NULL AND po_id IS NULL AND shipment_id IS NOT NULL AND lpb_id IS NULL) OR
      (pr_id IS NULL AND po_id IS NULL AND shipment_id IS NULL AND lpb_id IS NOT NULL)
    )
  );

  -- 6.2 Activity Log (Semua aktivitas user)
  CREATE TABLE IF NOT EXISTS activity_log (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id),
    user_email VARCHAR(255),
    user_role VARCHAR(50),
    action VARCHAR(100) NOT NULL,
    entity_type VARCHAR(50) NOT NULL,
    entity_id UUID,
    entity_name VARCHAR(255),
    description TEXT,
    old_data JSONB,
    new_data JSONB,
    ip_address VARCHAR(50), 
    user_agent TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
  );

  -- 6.3 Item Tracking (Track per item dari PR → Inventory)
  CREATE TABLE IF NOT EXISTS item_tracking (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    pr_item_id UUID REFERENCES purchase_requisition_item(id),
    po_item_id UUID REFERENCES purchase_order_item(id),
    shipment_item_id UUID REFERENCES shipment_item(id),
    lpb_item_id UUID REFERENCES lpb_item(id),
    inventory_id UUID REFERENCES inventory(id),
    asset_id UUID REFERENCES asset(id),
    product_id UUID REFERENCES master_product(id),
    product_code VARCHAR(100),
    item_name VARCHAR(255) NOT NULL,
    category_id UUID NOT NULL REFERENCES master_category(id),
    quantity_requested INTEGER,
    quantity_ordered INTEGER,
    quantity_shipped INTEGER,
    quantity_received INTEGER,
    quantity_in_stock INTEGER,
    unit VARCHAR(50),
    current_stage VARCHAR(50) NOT NULL CHECK (current_stage IN ('requested', 'ordered', 'shipped', 'received', 'in_stock')),
    is_complete BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
  );

  -- 6.4 Audit Trail (Immutable log)
  CREATE TABLE IF NOT EXISTS audit_trail (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    table_name VARCHAR(100) NOT NULL,
    record_id UUID NOT NULL,
    operation VARCHAR(20) NOT NULL CHECK (operation IN ('INSERT', 'UPDATE', 'DELETE')),
    user_id UUID REFERENCES users(id),
    username VARCHAR(100),
    old_values JSONB,
    new_values JSONB,
    changed_fields TEXT[],
    performed_at TIMESTAMPTZ DEFAULT NOW(),
    ip_address VARCHAR(50),
    user_agent TEXT
  );

  -- 6.5 Notification History
  CREATE TABLE IF NOT EXISTS notification_history (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id),
    recipient_email VARCHAR(255),
    notification_type VARCHAR(50) NOT NULL,
    title VARCHAR(255) NOT NULL,
    message TEXT NOT NULL,
    entity_type VARCHAR(50),
    entity_id UUID,
    entity_reference VARCHAR(100),
    status VARCHAR(50) DEFAULT 'sent' CHECK (status IN ('sent', 'delivered', 'read', 'failed')),
    sent_at TIMESTAMPTZ DEFAULT NOW(),
    read_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW()
  );

  -- ============================================
  -- SECTION 7: VIEWS (Dashboard & Summary)
  -- ============================================

  -- 7.1 Inventory Summary View
  CREATE OR REPLACE VIEW inventory_summary AS
  SELECT 
    i.id,
    i.product_id,
    p.product_code,
    p.name as product_name,
    i.category_id,
    c.name as category_name,
    i.quantity,
    i.unit,
    i.location,
    i.status,
    i.received_date
  FROM inventory i
  LEFT JOIN master_product p ON i.product_id = p.id
  LEFT JOIN master_category c ON i.category_id = c.id
  WHERE i.status = 'available'
  ORDER BY p.name;

  -- 7.2 Asset Summary View
  CREATE OR REPLACE VIEW asset_summary AS
  SELECT 
    a.id,
    a.asset_code,
    a.product_id,
    p.product_code,
    a.name,
    a.category_id,
    c.name as category_name,
    a.category as asset_category,
    a.status,
    a.quantity,
    a.assigned_to,
    u.full_name as assigned_to_name
  FROM asset a
  LEFT JOIN master_product p ON a.product_id = p.id
  LEFT JOIN master_category c ON a.category_id = c.id
  LEFT JOIN users u ON a.assigned_to = u.id
  ORDER BY a.asset_code;

  -- 7.3 Purchase Flow Summary View
  CREATE OR REPLACE VIEW purchase_flow_summary AS
  SELECT 
    pr.id as pr_id,
    pr.pr_number,
    pr.division_id,
    d.division_code,
    d.name as division_name,
    pr.processing_type,
    pr.status as pr_status,
    pr.created_at as pr_created_at,
    
    po.id as po_id,
    po.po_number,
    po.status as po_status,
    po.shipment_status,
    po.created_at as po_created_at,
    
    s.id as shipment_id,
    s.shipment_number,
    s.status as shipment_status_field,
    s.created_at as shipment_created_at,
    
    l.id as lpb_id,
    l.lpb_number,
    l.status as lpb_status,
    l.payment_status,
    l.created_at as lpb_created_at,
    
    EXTRACT(DAY FROM NOW() - pr.created_at) as days_since_pr,
    
    CASE 
      WHEN l.status = 'completed' THEN 'completed'
      WHEN l.status = 'draft' THEN 'receiving'
      WHEN s.status = 'received' THEN 'shipped'
      WHEN po.status = 'approved' THEN 'ordered'
      WHEN pr.status = 'approved' THEN 'approved'
      WHEN pr.status = 'pending' THEN 'pending'
      ELSE 'unknown'
    END as overall_status
    
  FROM purchase_requisition pr
  LEFT JOIN po_pr_mapping ppm ON pr.id = ppm.pr_id
  LEFT JOIN purchase_order po ON ppm.po_id = po.id
  LEFT JOIN shipment s ON po.id = s.po_id
  LEFT JOIN lpb l ON po.id = l.po_id
  LEFT JOIN divisions d ON pr.division_id = d.id
  ORDER BY pr.created_at DESC;

  -- ============================================
  -- SECTION 8: INDEXES (Performance Optimization)
  -- ============================================

  -- Master Data Indexes
  CREATE INDEX IF NOT EXISTS idx_product_category ON master_product(category_id);
  CREATE INDEX IF NOT EXISTS idx_user_division ON users(division_id);
  CREATE INDEX IF NOT EXISTS idx_user_role ON users(role);

  -- Purchase Flow Indexes
  CREATE INDEX IF NOT EXISTS idx_pr_division ON purchase_requisition(division_id);
  CREATE INDEX IF NOT EXISTS idx_pr_year ON purchase_requisition(year);
  CREATE INDEX IF NOT EXISTS idx_pr_status ON purchase_requisition(status);
  CREATE INDEX IF NOT EXISTS idx_po_supplier ON purchase_order(supplier_id);
  CREATE INDEX IF NOT EXISTS idx_po_status ON purchase_order(status);
  CREATE INDEX IF NOT EXISTS idx_shipment_po ON shipment(po_id);
  CREATE INDEX IF NOT EXISTS idx_lpb_po ON lpb(po_id);

  -- Inventory & Asset Indexes
  CREATE INDEX IF NOT EXISTS idx_inventory_product ON inventory(product_id);
  CREATE INDEX IF NOT EXISTS idx_inventory_category ON inventory(category_id);
  CREATE INDEX IF NOT EXISTS idx_inventory_status ON inventory(status);
  CREATE INDEX IF NOT EXISTS idx_asset_product ON asset(product_id);
  CREATE INDEX IF NOT EXISTS idx_asset_category ON asset(category_id);
  CREATE INDEX IF NOT EXISTS idx_asset_code ON asset(asset_code);
  CREATE INDEX IF NOT EXISTS idx_asset_status ON asset(status);
  CREATE INDEX IF NOT EXISTS idx_transaction_inventory ON inventory_transaction(inventory_id);
  CREATE INDEX IF NOT EXISTS idx_transaction_asset ON inventory_transaction(asset_id);

  -- Payment Indexes
  CREATE INDEX IF NOT EXISTS idx_payment_supplier ON payment(supplier_id);
  CREATE INDEX IF NOT EXISTS idx_payment_status ON payment(status);
  CREATE INDEX IF NOT EXISTS idx_payment_lpb_mapping ON payment_lpb_mapping(payment_id, lpb_id);

  -- Tracking Indexes
  CREATE INDEX IF NOT EXISTS idx_doc_tracking_pr ON document_tracking(pr_id);
  CREATE INDEX IF NOT EXISTS idx_doc_tracking_po ON document_tracking(po_id);
  CREATE INDEX IF NOT EXISTS idx_doc_tracking_type ON document_tracking(document_type);
  CREATE INDEX IF NOT EXISTS idx_activity_log_user ON activity_log(user_id);
  CREATE INDEX IF NOT EXISTS idx_activity_log_entity ON activity_log(entity_type, entity_id);
  CREATE INDEX IF NOT EXISTS idx_item_tracking_product ON item_tracking(product_id);
  CREATE INDEX IF NOT EXISTS idx_item_tracking_stage ON item_tracking(current_stage);

  -- ============================================
  -- SECTION 8: TRIGGERS (Auto-update timestamp)
  -- ============================================

  -- 8.1 Function untuk auto-update updated_at
  CREATE OR REPLACE FUNCTION update_updated_at_column()
  RETURNS TRIGGER AS $$
  BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
  END;
  $$ LANGUAGE plpgsql;

  -- 8.2 Apply triggers ke semua tabel dengan updated_at
  CREATE TRIGGER update_master_category_updated_at 
    BEFORE UPDATE ON master_category 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

  CREATE TRIGGER update_master_product_updated_at 
    BEFORE UPDATE ON master_product 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

  CREATE TRIGGER update_divisions_updated_at 
    BEFORE UPDATE ON divisions 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

  CREATE TRIGGER update_users_updated_at 
    BEFORE UPDATE ON users 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

  CREATE TRIGGER update_suppliers_updated_at 
    BEFORE UPDATE ON suppliers 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

  CREATE TRIGGER update_product_assessment_updated_at 
    BEFORE UPDATE ON product_assessment 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

  CREATE TRIGGER update_supplier_assessment_updated_at 
    BEFORE UPDATE ON supplier_assessment 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

  CREATE TRIGGER update_pr_updated_at 
    BEFORE UPDATE ON purchase_requisition 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

  CREATE TRIGGER update_po_updated_at 
    BEFORE UPDATE ON purchase_order 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

  CREATE TRIGGER update_shipment_updated_at 
    BEFORE UPDATE ON shipment 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

  CREATE TRIGGER update_lpb_updated_at 
    BEFORE UPDATE ON lpb 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

  CREATE TRIGGER update_inventory_updated_at 
    BEFORE UPDATE ON inventory 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

  CREATE TRIGGER update_asset_updated_at 
    BEFORE UPDATE ON asset 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

  CREATE TRIGGER update_payment_updated_at 
    BEFORE UPDATE ON payment 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

  CREATE TRIGGER update_item_tracking_updated_at 
    BEFORE UPDATE ON item_tracking 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

  -- ============================================
  -- SECTION 9: HELPER FUNCTIONS
  -- ============================================

  -- 9.1 Function untuk get tracking timeline
  CREATE OR REPLACE FUNCTION get_tracking_timeline(p_pr_id UUID)
  RETURNS TABLE (
    stage VARCHAR,
    document_number VARCHAR,
    status VARCHAR,
    changed_at TIMESTAMPTZ,
    changed_by_name VARCHAR
  ) AS $$
  BEGIN
    RETURN QUERY
    SELECT 
      dt.document_type::VARCHAR as stage,
      dt.document_number::VARCHAR,
      dt.current_status::VARCHAR,
      dt.changed_at,
      u.full_name::VARCHAR as changed_by_name
    FROM document_tracking dt
    LEFT JOIN users u ON dt.changed_by = u.id
    WHERE dt.pr_id = p_pr_id OR 
          dt.po_id IN (SELECT po_id FROM po_pr_mapping WHERE pr_id = p_pr_id) OR
          dt.shipment_id IN (SELECT s.id FROM shipment s 
                            JOIN po_pr_mapping ppm ON s.po_id = ppm.po_id 
                            WHERE ppm.pr_id = p_pr_id) OR
          dt.lpb_id IN (SELECT l.id FROM lpb l 
                        JOIN po_pr_mapping ppm ON l.po_id = ppm.po_id 
                        WHERE ppm.pr_id = p_pr_id)
    ORDER BY dt.changed_at ASC;
  END;
  $$ LANGUAGE plpgsql;

  -- ============================================
  -- END OF MIGRATION
  -- ============================================