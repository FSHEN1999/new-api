/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import { QUOTA_TYPE_VALUES } from '../constants'
import units from '../display-units.json'
import type { PricingModel } from '../types'

const displayUnits = new Map(Object.entries(units))

// Only project data for the public catalog. Admin editors and logs need the
// original billing mode, expression and quota type from the shared query.
export function catalogModel(model: PricingModel): PricingModel {
  const unit = displayUnits.get(model.model_name)
  if (!unit || model.billing_plugin_variants?.length) return model

  if (unit === 'audio_second' && model.billing_mode === 'tiered_expr') {
    // The adapter reports one output audio token per billed second.
    const match =
      /^\s*tier\(\s*"[^"]+"\s*,\s*ao\s*\*\s*(\d+(?:\.\d+)?)\s*\)\s*$/.exec(
        model.billing_expr ?? ''
      )
    if (!match || !Number.isFinite(Number(match[1]))) return model
    return {
      ...model,
      displayUnit: 'second',
      model_price: Number(match[1]) / 1_000_000,
      quota_type: QUOTA_TYPE_VALUES.REQUEST,
      billing_mode: 'ratio',
      billing_expr: undefined,
    }
  }
  if (
    (unit === 'second' || unit === 'request') &&
    model.quota_type === QUOTA_TYPE_VALUES.REQUEST &&
    model.billing_mode !== 'tiered_expr' &&
    !model.billing_expr &&
    Number.isFinite(model.model_price)
  ) {
    return { ...model, displayUnit: unit }
  }
  return model
}
