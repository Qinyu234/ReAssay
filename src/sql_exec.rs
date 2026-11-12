//! Engine 可挂的 profile SQL 执行钩子（实现在 `reassay-sql`）。

use crate::sql_subset::SafeSql;
use std::io;

/// 由边车实现：执行白名单 SQL、写 log、返回 instruction seq。
pub trait ProfileSqlExec: Send {
    fn exec_safe_sql(
        &mut self,
        stmt: &SafeSql,
        project_id: Option<&str>,
    ) -> io::Result<u64>;
}
