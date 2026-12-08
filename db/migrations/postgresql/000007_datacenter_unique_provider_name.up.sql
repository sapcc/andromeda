-- SPDX-FileCopyrightText: Copyright 2025 SAP SE or an SAP affiliate company
--
-- SPDX-License-Identifier: Apache-2.0

-- Remove duplicate (provider, name) rows keeping the oldest entry per pair.
DELETE FROM datacenter
WHERE id IN (
    SELECT id FROM (
        SELECT id,
               ROW_NUMBER() OVER (PARTITION BY provider, name ORDER BY created_at) AS rn
        FROM datacenter
    ) ranked
    WHERE rn > 1
);

ALTER TABLE datacenter ADD CONSTRAINT uq_datacenter_provider_name UNIQUE (provider, name);
