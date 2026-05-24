WITH seed AS (
    SELECT *
    FROM (VALUES
        ('dashboard', NULL, 'หน้าหลัก', '/', 'home', 'menu', 'dashboard.view', 10),
        ('members', NULL, 'สมาชิก', '/members', 'users', 'menu', 'members.view', 20),
        ('shares_deposits', NULL, 'หุ้นและเงินฝาก', '/shares-deposits', 'shield', 'menu', 'shares_deposits.view', 30),
        ('loans', NULL, 'เงินกู้', '/loans', 'user', 'menu', 'loans.view', 40),
        ('finance', NULL, 'การเงิน', '/finance', 'plus-square', 'menu', 'finance.view', 50),
        ('accounting', NULL, 'บัญชี', '/accounting', 'book', 'menu', 'accounting.view', 60),
        ('documents', NULL, 'เอกสาร', '/documents', 'file-text', 'menu', 'documents.view', 70),
        ('reports', NULL, 'รายงาน', '/reports', 'bar-chart', 'menu', 'reports.view', 80),
        ('notifications', NULL, 'แจ้งเตือน', '/notifications', 'bell', 'menu', 'notifications.view', 90),
        ('settings', NULL, 'ตั้งค่า', '/settings', 'settings', 'menu', 'settings.view', 100),
        ('settings.coop_info', 'settings', 'ข้อมูลสหกรณ์', '/settings/coop-info', 'building', 'menu', 'settings.coop_info.view', 110),
        ('settings.users_roles', 'settings', 'ผู้ใช้งานและสิทธิ์', '/settings/users-roles', 'users', 'menu', 'settings.users_roles.view', 120),
        ('settings.system', 'settings', 'ตั้งค่าระบบ', '/settings/system', 'settings', 'menu', 'settings.system.view', 130),
        ('settings.member_types', 'settings', 'ประเภทสมาชิก', '/settings/member-types', 'tag', 'menu', 'settings.member_types.view', 140),
        ('settings.approval', 'settings', 'ตั้งค่าการอนุมัติ', '/settings/approval', 'check-square', 'menu', 'settings.approval.view', 150),
        ('settings.document_numbers', 'settings', 'กำหนดเลขที่เอกสาร', '/settings/document-numbers', 'hash', 'menu', 'settings.document_numbers.view', 160),
        ('settings.login_history', 'settings', 'ประวัติการเข้าใช้งาน', '/settings/login-history', 'history', 'menu', 'settings.login_history.view', 170)
    ) AS rows(code, parent_code, name, path, icon, menu_type, permission_key, sort_order)
)
INSERT INTO master.menu (parent_id, code, name, path, icon, menu_type, permission_key, sort_order)
SELECT
    parent.id,
    seed.code,
    seed.name,
    seed.path,
    seed.icon,
    seed.menu_type,
    seed.permission_key,
    seed.sort_order
FROM seed
LEFT JOIN master.menu parent
    ON parent.code = seed.parent_code
    AND parent.deleted_at IS NULL
WHERE NOT EXISTS (
    SELECT 1
    FROM master.menu existing
    WHERE lower(existing.code) = lower(seed.code)
      AND existing.deleted_at IS NULL
);

WITH seed AS (
    SELECT *
    FROM (VALUES
        ('members.create_update', 'members', 'เพิ่ม/แก้ไขข้อมูลสมาชิก', 'members.create_update', 21),
        ('members.search_report', 'members', 'ค้นหาสมาชิก, รายงานสมาชิก', 'members.search_report', 22),
        ('members.print_card', 'members', 'พิมพ์บัตรสมาชิก', 'members.print_card', 23),
        ('members.terminate', 'members', 'พ้นสภาพสมาชิก', 'members.terminate', 24),

        ('shares_deposits.shares_manage', 'shares_deposits', 'จัดการหุ้น', 'shares_deposits.shares_manage', 31),
        ('shares_deposits.deposits_manage', 'shares_deposits', 'จัดการเงินฝาก', 'shares_deposits.deposits_manage', 32),
        ('shares_deposits.shares_adjust', 'shares_deposits', 'ปรับปรุงยอดหุ้น', 'shares_deposits.shares_adjust', 33),
        ('shares_deposits.close_deposit', 'shares_deposits', 'ปิดบัญชีเงินฝาก', 'shares_deposits.close_deposit', 34),

        ('loans.manage', 'loans', 'จัดการเงินกู้', 'loans.manage', 41),
        ('loans.approve', 'loans', 'อนุมัติเงินกู้', 'loans.approve', 42),

        ('finance.receive_pay', 'finance', 'รับ-จ่ายเงิน', 'finance.receive_pay', 51),
        ('finance.transfer', 'finance', 'โอนเงินระหว่างบัญชี', 'finance.transfer', 52),
        ('finance.cheque', 'finance', 'เช็ค/พิมพ์เช็ค', 'finance.cheque', 53),

        ('accounting.journal', 'accounting', 'บันทึกบัญชี', 'accounting.journal', 61),
        ('accounting.review_edit', 'accounting', 'ตรวจสอบ/แก้ไขบัญชี', 'accounting.review_edit', 62),
        ('accounting.close_period', 'accounting', 'ปิดงบการเงิน', 'accounting.close_period', 63),

        ('documents.manage', 'documents', 'จัดการเอกสาร', 'documents.manage', 71),
        ('documents.approve', 'documents', 'อนุมัติเอกสาร', 'documents.approve', 72),

        ('reports.finance', 'reports', 'รายงานการเงิน', 'reports.finance', 81),
        ('reports.members', 'reports', 'รายงานสมาชิก', 'reports.members', 82),
        ('reports.accounting', 'reports', 'รายงานบัญชี', 'reports.accounting', 83),
        ('reports.export', 'reports', 'ส่งออกรายงาน (Export)', 'reports.export', 84),

        ('settings.system_permission', 'settings', 'ตั้งค่าระบบ', 'settings.system', 101),
        ('settings.users_roles_permission', 'settings', 'จัดการผู้ใช้งานและสิทธิ์', 'settings.users_roles', 102),
        ('settings.document_numbers_permission', 'settings', 'กำหนดเลขที่เอกสาร', 'settings.document_numbers', 103),
        ('settings.approval_permission', 'settings', 'ตั้งค่าการอนุมัติ', 'settings.approval', 104)
    ) AS rows(code, parent_code, name, permission_key, sort_order)
)
INSERT INTO master.menu (parent_id, code, name, path, icon, menu_type, permission_key, sort_order)
SELECT
    parent.id,
    seed.code,
    seed.name,
    NULL,
    NULL,
    'permission',
    seed.permission_key,
    seed.sort_order
FROM seed
JOIN master.menu parent
    ON parent.code = seed.parent_code
    AND parent.deleted_at IS NULL
WHERE NOT EXISTS (
    SELECT 1
    FROM master.menu existing
    WHERE lower(existing.code) = lower(seed.code)
      AND existing.deleted_at IS NULL
);
