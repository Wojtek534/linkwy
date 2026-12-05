package repository

// The SQLite driver stores RFC3339 timestamps with optional nanoseconds and a UTC offset. Strip the
// fraction before converting seconds, so SQLite cannot round it to milliseconds or the next second.
// Compare the fractional digits separately, padded to nine places, without floating-point arithmetic.
const deletionInstantColumns = `
 unixepoch(substr(deleted_at,1,19) || CASE WHEN substr(deleted_at,-1)='Z' THEN 'Z' ELSE substr(deleted_at,-6) END) AS deleted_second,
 CAST(CASE WHEN substr(deleted_at,20,1)='.' THEN
  substr(substr(deleted_at,21,length(deleted_at)-20-CASE WHEN substr(deleted_at,-1)='Z' THEN 1 ELSE 6 END) || '000000000',1,9)
 ELSE '0' END AS INTEGER) AS deleted_nano`
