const MODEL = "magi-2";
const NATIVE = "/v2/generations";
const ARK = "/compatible/ark/api/v3/contents/generations/tasks";
const RATIOS = ["21:9", "16:9", "4:3", "1:1", "3:4", "9:16"];

export const meta = {
  apiVersion: 1,
  key: "magi",
  name: "MAGI-2 Video",
  version: "1.1.0",
  author: { name: "OmniRouters" },
  description: {
    zh: "MAGI-2 文生视频、多素材参考、首帧与首尾帧生成。官方填服务根地址，DMC 在根地址后加 /miga。",
    en: "MAGI-2 text, reference and keyframe video. Use the official origin or append /miga to the DMC origin.",
  },
  baseUrl: "https://api.sandai.cn",
  models: [MODEL],
  fetchMode: "per_task",
  usageSchema: {
    seconds: { type: "number", unit: "second", max: 30, description: { zh: "1080p 成片时长", en: "1080p output duration" } },
  },
  usageExamples: [{ label: "1080p", facts: { seconds: 5 } }],
  protocols: ["openai_video"],
  routes: [
    { method: "POST", path: "/miga" + NATIVE, type: "submit", models: [MODEL], decode: "create", render: "created" },
    { method: "GET", path: "/miga" + NATIVE + "/:task_id", type: "query", render: "status" },
    { method: "POST", path: "/miga" + ARK, type: "submit", models: [MODEL], decode: "createArk", render: "created" },
    { method: "GET", path: "/miga" + ARK + "/:task_id", type: "query", render: "arkStatus" },
  ],
};

function object(value, field) {
  if (!value || typeof value !== "object" || Array.isArray(value)) throw new Error(field + " must be an object");
  return value;
}

function onlyFields(obj, names) {
  for (const key of Object.keys(obj)) {
    if (!names.includes(key)) throw new Error("unsupported field: " + key);
  }
}

function validURL(url) {
  return typeof url === "string" && url.length <= 8192 &&
    /^https:\/\/[^\s/?#@\\]+(?:[/?][^\s#\\]*)?$/i.test(url);
}

const MEDIA = {
  reference_image: "image", reference_video: "video", reference_audio: "audio",
  first_frame: "image", last_frame: "image",
};

function validInlineMedia(url, media) {
  if (typeof url !== "string" || url.length > 64000000) return false;
  const comma = url.indexOf(",");
  if (comma < 0 || comma > 32) return false;
  const prefix = url.slice(0, comma);
  const supported = media === "image"
    ? /^data:image\/(jpe?g|png|webp|gif|bmp|tiff|heic|heif);base64$/i.test(prefix)
    : media === "audio" && /^data:audio\/(mpeg|mp3|wav|x-wav);base64$/i.test(prefix);
  const data = url.slice(comma + 1);
  return supported && data.length > 0 && data.length % 4 === 0 && /^[A-Za-z0-9+/]+={0,2}$/.test(data);
}

function validateParts(items, ark) {
  if (!Array.isArray(items) || items.length < 1 || items.length > 21) {
    throw new Error((ark ? "content" : "parts") + " requires 1 to 21 items");
  }
  const remaining = { reference_image: 10, reference_video: 5, reference_audio: 5, first_frame: 1, last_frame: 1 };
  let texts = 0;
  let references = 0;
  let officialOnly = false;
  for (const item of items) {
    object(item, "item");
    if (item.type === "text") {
      onlyFields(item, ["type", "text"]);
      if (typeof item.text !== "string" || !item.text.trim() || Array.from(item.text).length > 15000) {
        throw new Error("text must contain 1 to 15000 characters");
      }
      texts++;
      continue;
    }
    let role = ark ? item.role : item.type;
    if (ark && role == null && item.type === "image_url") {
      if (items.filter(entry => entry && entry.type !== "text").length !== 1) throw new Error("image role required");
      role = "first_frame";
      officialOnly = true;
    }
    if (typeof role !== "string" || !Object.prototype.hasOwnProperty.call(remaining, role) || remaining[role] === 0) {
      throw new Error("invalid reference type or count");
    }
    remaining[role]--;
    if (role.startsWith("reference_")) references++;
    else if (!ark) throw new Error("use the Ark endpoint for frames");
    const media = MEDIA[role];
    const field = ark ? media + "_url" : media;
    if (ark && item.type !== field) throw new Error("media type does not match role");
    onlyFields(item, ark ? ["type", "role", field] : ["type", field]);
    onlyFields(object(item[field], field), ["url"]);
    const url = item[field].url;
    if (validURL(url)) continue;
    if (!ark || !validInlineMedia(url, media)) throw new Error("invalid " + field + ".url");
    officialOnly = true;
  }
  if (texts > 1 || (!ark && texts !== 1)) throw new Error("invalid text item count");
  if (!ark) return { action: references ? "reference_to_video" : "text_to_video", officialOnly: false };
  if (remaining.first_frame === 0) {
    if (references) throw new Error("frames cannot be mixed with references");
    return {
      action: remaining.last_frame === 0 ? "first_last_frame" : "first_frame",
      officialOnly: officialOnly || !texts,
    };
  }
  if (remaining.last_frame === 0) throw new Error("first_frame is required");
  return { action: references ? "ark_reference_to_video" : "ark_text_to_video", officialOnly: true };
}

function seconds(value) {
  if (value === -1) return 30;
  if (!Number.isInteger(value) || value < 4 || value > 30) throw new Error("duration must be an integer from 4 to 30 or -1");
  return value;
}

function validate(body, ark) {
  object(body, "request");
  const ratio = ark ? "ratio" : "aspectRatio";
  const audio = ark ? "generate_audio" : "generateAudio";
  const enhance = ark ? "enhance_prompt" : "enhancePrompt";
  const identifier = ark ? "safety_identifier" : "safetyIdentifier";
  const items = ark ? "content" : "parts";
  const extras = [enhance, identifier, "watermark"];
  if (ark) extras.push("seed", "omni_reference_task_type");
  onlyFields(body, ["model", "duration", "resolution", items, ratio, audio, "seed"].concat(extras));
  seconds(body.duration);
  const customRatio = !RATIOS.includes(body[ratio]);
  if (customRatio && body[ratio] !== "adaptive" &&
      (ark || typeof body[ratio] !== "string" || !/^[1-9]\d{0,4}:[1-9]\d{0,4}$/.test(body[ratio]))) {
    throw new Error("invalid " + ratio);
  }
  if (body.resolution == null || (!ark && typeof body.resolution === "string" && !body.resolution.trim())) {
    delete body.resolution;
  } else if (body.resolution !== "1080p") throw new Error("resolution must be 1080p");
  if (ark && body[enhance] === null) delete body[enhance];
  if (ark && body[identifier] === null) delete body[identifier];
  for (const field of [audio, enhance, "watermark"]) {
    if (body[field] !== undefined && typeof body[field] !== "boolean") throw new Error(field + " must be a boolean");
  }
  if (body[identifier] !== undefined && (typeof body[identifier] !== "string" || !/^[!-~]{1,64}$/.test(body[identifier]))) {
    throw new Error("invalid " + identifier);
  }
  if (body.omni_reference_task_type !== undefined && body.omni_reference_task_type !== "auto") {
    throw new Error("omni_reference_task_type must be auto");
  }
  if (body.seed !== undefined && (!Number.isInteger(body.seed) || body.seed < -1 || body.seed > 4294967295)) {
    throw new Error("invalid seed");
  }
  const mode = validateParts(body[items], ark);
  mode.officialOnly = mode.officialOnly || body.duration === -1 || customRatio || extras.some(field => body[field] !== undefined);
  return mode;
}

function readBody(ctx) {
  if (!ctx.body || ctx.body.kind !== "json") throw new Error("JSON body required");
  return object(ctx.body.value, "request");
}

function submission(body, ark) {
  const { action, officialOnly } = validate(body, ark);
  return { kind: "submit", model: body.model, action, officialOnly, requestBody: body };
}

function usesArk(action) {
  return action === "first_frame" || action === "first_last_frame" ||
    action === "ark_text_to_video" || action === "ark_reference_to_video";
}

function endpoint(base, action) {
  return base.replace(/\/+$/, "") + (usesArk(action) ? ARK : NATIVE);
}

function isDMC(base) {
  return /\/miga\/*$/.test(base);
}

export function buildSubmitRequest(ctx) {
  const req = ctx.requestBody;
  const { action, officialOnly } = validate(req, req.content !== undefined);
  if (officialOnly && isDMC(ctx.baseUrl)) throw new Error("selected channel does not support this request");
  const headers = { Authorization: "Bearer " + ctx.apiKey, "Content-Type": "application/json" };
  if (isDMC(ctx.baseUrl) && ctx.publicTaskId) headers["Idempotency-Key"] = ctx.publicTaskId;
  return {
    url: endpoint(ctx.baseUrl, action), method: "POST", headers, action,
    body: Object.assign({}, req, { model: ctx.upstreamModel || MODEL }),
  };
}

export function extractUsage(ctx) {
  return { seconds: seconds(ctx.requestBody.duration) };
}

export function extractUsageOnComplete(ctx, _result, body) {
  if (!ctx.state || !ctx.state.autoDuration || !body || body.status !== "succeeded") return null;
  const duration = usesArk(ctx.action) ? body.duration : body.output && body.output.duration;
  if (!Number.isInteger(duration) || duration < 4 || duration > 30) return null;
  return { seconds: duration };
}

function checkedID(id) {
  if (typeof id !== "string" || !/^[A-Za-z0-9_-]{1,191}$/.test(id)) throw new Error("invalid task id");
  return id;
}

export function parseSubmitResponse(ctx, resp) {
  const id = checkedID(resp.body && resp.body.id);
  const state = { baseUrl: ctx.baseUrl.replace(/\/+$/, ""), autoDuration: ctx.requestBody.duration === -1 };
  const taskData = { id };
  for (const key of ["safetyIdentifier", "safety_identifier"]) {
    if (ctx.requestBody[key] !== undefined) taskData[key] = ctx.requestBody[key];
  }
  return { taskId: id, taskData, state };
}

function checkChannel(ctx) {
  if (ctx.state && ctx.state.baseUrl !== ctx.baseUrl.replace(/\/+$/, "")) throw new Error("task channel address changed");
}

export function buildQueryRequest(ctx) {
  checkChannel(ctx);
  return {
    url: endpoint(ctx.baseUrl, ctx.action) + "/" + checkedID(ctx.taskId),
    method: "GET", headers: { Authorization: "Bearer " + ctx.apiKey },
  };
}

function videoURL(body, action) {
  return usesArk(action) ? body.content && body.content.video_url : body.output && body.output.videoUrl;
}

function artifactPath(id) {
  return "/v1/tasks/" + checkedID(id) + "/artifacts/video/content";
}

export function parseTaskResult(ctx, body) {
  if (!body || body.id !== ctx.taskId) return { status: "UNKNOWN", reason: "task id mismatch" };
  switch (body.status) {
    case "queued": return { status: "QUEUED" };
    case "processing":
    case "running": return { status: "IN_PROGRESS" };
    case "succeeded": {
      const url = videoURL(body, ctx.action);
      if (isDMC(ctx.baseUrl) ? url !== artifactPath(ctx.taskId) : !validURL(url)) {
        return { status: "UNKNOWN", reason: "video unavailable" };
      }
      // Let the gateway build the public proxy URL. Both download modes use the original task.
      return { status: "SUCCESS" };
    }
    case "failed":
    case "canceled":
    case "cancelled":
    case "expired":
      return { status: "FAILURE", reason: body.error && body.error.message || "video generation " + body.status };
    default: return { status: "UNKNOWN" };
  }
}

export function listArtifacts(task) {
  return task.status === "SUCCESS" ? [{ key: "video", type: "video" }] : [];
}

export function buildContentRequest(ctx) {
  checkChannel(ctx);
  if (ctx.artifactKey !== "video" || ctx.status !== "SUCCESS" || ctx.data.id !== ctx.upstreamTaskId) throw new Error("artifact_not_found");
  const url = videoURL(ctx.data, ctx.action);
  if (isDMC(ctx.baseUrl)) {
    const path = artifactPath(ctx.upstreamTaskId);
    if (url !== path) throw new Error("invalid video path");
    return { url: ctx.baseUrl.replace(/\/miga\/*$/, "") + path, method: "GET", headers: { Authorization: "Bearer " + ctx.apiKey } };
  }
  if (!validURL(url)) throw new Error("invalid video URL");
  return { url, method: "GET", credentialless: true };
}

function statusResponse(task, ark) {
  let status = "queued";
  const data = task.data || {};
  if (task.status === "IN_PROGRESS") status = ark ? "running" : "processing";
  if (task.status === "SUCCESS") status = "succeeded";
  if (task.status === "FAILURE") {
    status = "failed";
    if (data.status === "cancelled" || data.status === "canceled") status = ark ? "cancelled" : "canceled";
    if (ark && data.status === "expired") status = "expired";
  }
  const result = { id: task.task_id, status };
  if (ark) {
    result.model = task.model;
    result.created_at = task.created_at;
    result.updated_at = task.updated_at || task.created_at;
    result.service_tier = "default";
    result.draft = false;
    if (status === "succeeded") result.content = { video_url: artifactPath(task.task_id) };
  } else {
    result.createdAt = new Date(task.created_at * 1000).toISOString();
    result.output = status === "succeeded" ? { videoUrl: artifactPath(task.task_id), urlExpiresAt: null } : null;
    result.error = null;
  }
  const identifier = ark ? "safety_identifier" : "safetyIdentifier";
  if (typeof data[identifier] === "string") result[identifier] = data[identifier];
  if (status === "succeeded") {
    const fields = ark
      ? ["duration", "framespersecond", "seed", "resolution", "ratio", "generate_audio"]
      : ["duration", "aspectRatio", "resolution", "seed", "width", "height", "mediaDuration"];
    const source = ark ? data : data.output;
    const target = ark ? result : result.output;
    for (const field of fields) {
      if (source && ["number", "string", "boolean"].includes(typeof source[field])) target[field] = source[field];
    }
  }
  if (status === "failed" || status === "expired") {
    result.error = { code: data.error && data.error.code || "task_failed", message: task.fail_reason || "video generation failed" };
  }
  return result;
}

export const native = {
  create: function (ctx) { return submission(readBody(ctx), false); },
  createArk: function (ctx) { return submission(readBody(ctx), true); },
  created: function (_ctx, task) { return { id: task.task_id }; },
  status: function (_ctx, task) { return statusResponse(task, false); },
  arkStatus: function (_ctx, task) { return statusResponse(task, true); },
  error: function (ctx, err) {
    if (ctx.path.includes("/compatible/ark/")) {
      return { error: { code: err.httpStatus === 400 ? "InvalidParameter" : err.code, message: err.message, request_id: err.requestId } };
    }
    const result = { code: err.httpStatus === 400 ? "invalid_parameter" : err.code, message: err.message };
    if (err.httpStatus === 400 && err.message.includes("duration must be")) {
      result.details = { duration: "duration must be an integer from 4 to 30 or -1" };
    }
    return result;
  },
};

export const protocols = {
  openai_video: {
    decodeRequest: function (ctx) {
      const req = readBody(ctx);
      if (req.parts !== undefined || req.content !== undefined) return submission(req, req.content !== undefined);
      onlyFields(req, ["model", "prompt", "seconds", "duration", "aspect_ratio", "resolution", "generate_audio",
        "enhance_prompt", "watermark", "safety_identifier",
        "input_reference", "last_frame", "reference_images", "reference_videos", "reference_audios", "seed"]);
      if (req.seconds !== undefined && req.duration !== undefined) throw new Error("choose seconds or duration");
      const body = { model: ctx.model || req.model, duration: req.duration };
      if (req.seconds !== undefined) {
        if (typeof req.seconds === "string" && !/^[0-9]{1,2}$/.test(req.seconds)) throw new Error("invalid seconds");
        body.duration = typeof req.seconds === "string" ? Number(req.seconds) : req.seconds;
      }
      if (req.resolution !== undefined) body.resolution = req.resolution;
      if (req.watermark !== undefined) body.watermark = req.watermark;
      if (req.seed !== undefined) body.seed = req.seed;
      const items = [{ type: "text", text: req.prompt }];
      const ark = req.input_reference !== undefined || req.last_frame !== undefined;
      if (ark) {
        if (req.enhance_prompt !== undefined) body.enhance_prompt = req.enhance_prompt;
        if (req.safety_identifier !== undefined) body.safety_identifier = req.safety_identifier;
        for (const field of ["input_reference", "last_frame"]) {
          if (req[field] !== undefined) items.push({ type: "image_url", role: field === "input_reference" ? "first_frame" : field, image_url: { url: req[field] } });
        }
        body.content = items;
        body.ratio = req.aspect_ratio;
        if (req.generate_audio !== undefined) body.generate_audio = req.generate_audio;
      } else {
        body.parts = items;
        body.aspectRatio = req.aspect_ratio;
        if (req.generate_audio !== undefined) body.generateAudio = req.generate_audio;
        if (req.enhance_prompt !== undefined) body.enhancePrompt = req.enhance_prompt;
        if (req.safety_identifier !== undefined) body.safetyIdentifier = req.safety_identifier;
      }
      for (const media of ["image", "video", "audio"]) {
        const refs = req["reference_" + media + "s"];
        if (refs === undefined) continue;
        if (ark || !Array.isArray(refs) || refs.length > 10) throw new Error("invalid references");
        for (const url of refs) items.push({ type: "reference_" + media, [media]: { url } });
      }
      return submission(body, ark);
    },
    render: function (_ctx, task) {
      if (task.status === "FAILURE") return { error: { code: "video_generation_failed", message: task.fail_reason || "video generation failed" } };
      return {};
    },
  },
};
