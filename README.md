
```bash
sqlcmd -S localhost -U sa -P 'YourStrong!Passw0rd' -i init.sql
```


Enable for table:

```sql
USE mydb;
GO

EXEC sys.sp_cdc_enable_table
    @source_schema = 'dbo',
    @source_name = 'users',
    @role_name = NULL;
GO
```

Check if CDC is enabled: 
```sql
select * from sys.databases
```
and check for `is_cdc_enabled` column;

Query CDC Table:

```sql
USE mydb;
GO

SELECT * FROM cdc.dbo_users_CT;
GO
```

```
DECLARE @from_lsn binary(10) = sys.fn_cdc_get_min_lsn('dbo_users');
DECLARE @to_lsn binary(10) = sys.fn_cdc_get_max_lsn();

SELECT * 
FROM cdc.fn_cdc_get_all_changes_dbo_users(@from_lsn, @to_lsn, 'all');
```

Other useful links:

- https://gist.github.com/NISH1001/e1b13457f6f4515314493e7da75962f1
