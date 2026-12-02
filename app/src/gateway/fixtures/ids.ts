/**
 * Stable identifiers shared by every fixture module.
 *
 * `wp_id` is a canonical UUID text (`meta_workspaces.wp_id`); branch ids are
 * opaque strings, as the DDL allows.
 */

export const WP_ID = '1f0f4a52-9c1e-7a3b-8f21-6d4a2c9e0b17';

export const BRANCH_MAIN = 'br_harbor_main';
export const BRANCH_PROBE = 'br_harbor_probe';
export const BRANCH_FORK = 'br_harbor_fork_3f9c';

/** Copy-mount prefix for the fork lane (`workspace_copy_mounts.mount_path`). */
export const MOUNT_FORK = 'harbor/fs_1/@fork-3f9c';

/** Session ids double as principals (`session:<id>/agent`). */
export const S_MAIN = 's_01';
export const S_PROBE = 's_02';
export const S_STOPPED = 's_03';
export const S_APPROVE = 's_04';
export const S_TOOL = 's_05';
