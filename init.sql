CREATE DATABASE mydb;
GO

USE mydb;
GO

-- enable CDC on server
EXEC sys.sp_cdc_enable_db
GO

-- create users table for test data
CREATE TABLE users (
    id INT PRIMARY KEY,
    name NVARCHAR(100)
);
GO

-- enable CDC on table
EXEC sys.sp_cdc_enable_table
    @source_schema = 'dbo',
    @source_name   = 'users',
    @role_name     = NULL;
GO

-- create CDC changes
INSERT INTO users VALUES (1, 'Alice'), (2, 'Bob');
INSERT INTO users VALUES (3, 'Trevor'), (4, 'Amy');
DELETE FROM users WHERE id = 3;
UPDATE users SET name = 'Michelle' WHERE id = 4;
GO
