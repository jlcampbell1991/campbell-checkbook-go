-- Remove seeded transactions
DELETE FROM checkbook_transactions WHERE id IN ('tx1', 'tx2');
