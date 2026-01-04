-- =========================================================
-- SCRIPT: HAPUS DATA BUDI SANTOSO (budi@mhs.ac.id)
-- =========================================================
-- Menghapus user beserta semua data terkait:
-- - Notifications
-- - Loans
-- - User record
-- =========================================================

-- 1. HAPUS NOTIFICATIONS YANG BERHUBUNGAN DENGAN BUDI
DELETE FROM notifications
WHERE user_id IN (
    SELECT id FROM users WHERE email = 'budi@mhs.ac.id'
);

-- 2. HAPUS LOANS YANG BERHUBUNGAN DENGAN BUDI
DELETE FROM loans
WHERE user_id IN (
    SELECT id FROM users WHERE email = 'budi@mhs.ac.id'
);

-- 3. HAPUS USER BUDI
DELETE FROM users
WHERE email = 'budi@mhs.ac.id';

-- 4. VERIFIKASI PENGHAPUSAN
SELECT
    '=== VERIFIKASI PENGHAPUSAN DATA BUDI ===' as status,
    CASE
        WHEN NOT EXISTS (SELECT 1 FROM users WHERE email = 'budi@mhs.ac.id')
        THEN '✅ User Budi berhasil dihapus'
        ELSE '❌ User Budi masih ada'
    END as user_status,
    (SELECT COUNT(*) FROM notifications n
     JOIN users u ON u.id = n.user_id
     WHERE u.email = 'budi@mhs.ac.id') as notifications_deleted,
    (SELECT COUNT(*) FROM loans l
     JOIN users u ON u.id = l.user_id
     WHERE u.email = 'budi@mhs.ac.id') as loans_deleted;

-- 5. TAMPILKAN USER YANG TERSISA
SELECT
    '=== USER YANG MASIH ADA ===' as info,
    id,
    name,
    email,
    role,
    created_at
FROM users
ORDER BY created_at DESC;







