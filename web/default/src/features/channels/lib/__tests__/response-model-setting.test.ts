import assert from "node:assert/strict";
import { test } from "node:test";
import { channelSchema } from "../../types";
import {
  buildSettingJSON,
  transformChannelToFormDefaults,
} from "../channel-form";

test("response model setting defaults off and round-trips independently of model mapping", () => {
  const channel = channelSchema.parse({
    id: 1,
    type: 1,
    name: "A",
    key: "",
    status: 1,
    response_time: 0,
    created_time: 0,
    test_time: 0,
    balance_updated_time: 0,
    model_mapping: '{"public":"provider"}',
  });
  const defaults = transformChannelToFormDefaults(channel);
  assert.equal(defaults.return_requested_model, false);
  assert.equal(
    JSON.parse(buildSettingJSON(defaults)).return_requested_model,
    undefined,
  );
  const setting = buildSettingJSON({
    ...defaults,
    return_requested_model: true,
  });
  const reopened = transformChannelToFormDefaults({ ...channel, setting });
  assert.equal(reopened.return_requested_model, true);
  assert.equal(reopened.model_mapping, defaults.model_mapping);
  assert.equal(
    JSON.parse(buildSettingJSON({ ...reopened, return_requested_model: false }))
      .return_requested_model,
    undefined,
  );
});
