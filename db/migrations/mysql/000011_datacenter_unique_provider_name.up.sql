-- SPDX-FileCopyrightText: Copyright 2025 SAP SE or an SAP affiliate company
--
-- SPDX-License-Identifier: Apache-2.0

-- Remove duplicate (provider, name) rows keeping the oldest entry per pair.
DELETE d1 FROM datacenter d1
INNER JOIN datacenter d2
    ON d1.provider = d2.provider AND d1.name = d2.name AND d1.created_at > d2.created_at;

ALTER TABLE datacenter ADD CONSTRAINT uq_datacenter_provider_name UNIQUE (provider, name);
