-- Add column "baseline_value" to table: "goal_metrics"
ALTER TABLE `goal_metrics` ADD COLUMN `baseline_value` real NULL;
-- Add column "maintain_min_value" to table: "goal_metrics"
ALTER TABLE `goal_metrics` ADD COLUMN `maintain_min_value` real NULL;
-- Add column "maintain_max_value" to table: "goal_metrics"
ALTER TABLE `goal_metrics` ADD COLUMN `maintain_max_value` real NULL;
-- Add column "revision" to table: "goal_metrics"
ALTER TABLE `goal_metrics` ADD COLUMN `revision` integer NOT NULL DEFAULT 1;
