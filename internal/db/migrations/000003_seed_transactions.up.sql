-- Seed the checkbook_transactions table with sample data
INSERT INTO checkbook_transactions (id, date, memo, amount, category, line_item_id, line_item, line_item_balance, reconciled, account_id, location_id)
VALUES
    ('tx1', '2023-01-02', 'Coffee', -3.50, 'Food', 'li1', 'Coffee', -3.50, FALSE, 'acc1', 'loc1'),
    ('tx2', '2023-01-03', 'Salary', 2500.00, 'Income', 'li2', 'Salary', 2500.00, TRUE, 'acc1', 'loc1');
