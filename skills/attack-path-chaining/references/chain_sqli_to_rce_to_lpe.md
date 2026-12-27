# Chain: SQLi → RCE → local privilege escalation

Escalate a confirmed SQL injection to command execution, then from the DB/OS
service account to root/SYSTEM. Advance only on proof.

## Stage 1 — confirm the SQLi and fingerprint the backend

- Prove the injection (`record_fact` for the verbatim error/differential/time
  receipt). Identify the DBMS and version (`knowledge_lookup` `cwe=CWE-89` for
  context) and whether you are stacked-queries capable or only UNION/error/blind.

## Stage 2 — reach command execution

Pick the RCE path the backend actually supports, and prove it with a benign marker:

- **PostgreSQL**: `COPY ... TO PROGRAM`, `lo_import`, `pg_read_file`/`pg_ls_dir`
  for read → write a shell/webshell only if authorized.
- **MySQL**: `SELECT ... INTO OUTFILE` (needs `secure_file_priv` off), `LOAD_FILE`
  for read, UDF if the plugin dir is writable.
- **MSSQL**: `xp_cmdshell` (enable only if authorized and revert), `OPENROWSET`.
- Confirm with `id`/`whoami` output; `record_fact` (`confidence=observed`). If the
  backend blocks every RCE path, `record_fact` (`outcome=blocked`) and stop.

## Stage 3 — establish the OS foothold

- Record the service account, OS/build, and network position (see the
  `post-exploitation` skill). `record_capability` (`verb=execute`, `object` = the
  host, `status=held`, `proving_ids` = the RCE fact/finding).

## Stage 4 — local privilege escalation

- Enumerate read-only (SUID/SGID/capabilities, writable service paths, scheduled
  tasks, sudo misconfig, kernel/EDR patch level).
- Choose one path, confirm with a protected read or an elevated token, revert the
  state change, then `report_finding` (`vulnclass=privilege_escalation`) and
  `record_capability` (`verb=gain`, `object=root|SYSTEM`).

## Report

Report the chain as one `report_finding` (`severity=critical`) with each stage's
proof id in `evidence`. If a stage is unproven (e.g. RCE blocked), report only up
to the last proven stage — a SQLi with no RCE is a SQLi finding, not an RCE.
