const Q4_MODEL = "viduq4-preview";
const Q4_NATIVE_ACTIONS = {
  "/ent/v2/text2video": "text_to_video",
  "/ent/v2/img2video": "image_to_video",
  "/ent/v2/start-end2video": "first_tail_to_video",
  "/ent/v2/reference2video": "reference_to_video",
};
// Use the account's image/reference estimates for all four generation modes.
const Q4_CREDITS_PER_SECOND = { "540p": 9, "720p": 16, "1080p": 16, "2K": 32, "4K": 64 };
// Keep the existing settlement guard independent of the reservation estimate.
const Q4_MAX_CREDITS = 16 * 78;

const REPLICATE_QUALITY_BY_RESOLUTION = {
  "540p": ["fast", "standard"],
  "720p": ["fast", "standard", "plus", "medium", "high"],
  "1080p": ["fast", "standard", "plus", "high"],
};

export const meta = {
  apiVersion: 1,
  key: "vidu",
  name: "Vidu",
  icon: "Vidu.Color",
  description: {
    en: "Shengshu Vidu video generation, AI music videos, narrated dramas, short plays, and one-click video solutions",
    zh: "生数 Vidu 视频生成、AI MV、解说剧、短剧和一键视频方案",
  },
  version: "1.3.0",
  author: { name: "QuantumNous" },
  channelTypes: [52],
  models: [Q4_MODEL, "viduq2", "viduq1", "vidu2.0", "vidu1.5", "agent-mv-1.0", "agent-mv-2.0", "agent-explain-comic-1.0", "agent-short-play-1.0", "agent-video-replicate-1.0", "agent-general-film-1.0", "agent-ecommerce-ad-1.0", "agent-drama-ad-1.0"],
  fetchMode: "per_task",
  usageSchema: {
    credits: {
      type: "number",
      unit: "credit",
      description: { en: "estimated/actual Vidu credits", zh: "预估/实际的 Vidu 积分" },
    },
    duration: {
      type: "number",
      unit: "second",
      description: { en: "Requested video duration in seconds.", zh: "请求的视频时长，单位为秒。" },
    },
    resolution: {
      enum: ["360p", "540p", "720p", "1080p"],
      description: { en: "Requested output video resolution.", zh: "请求的输出视频分辨率。" },
    },
  },
  // credits is 0 in examples because this plugin does not estimate vendor credits;
  // schema completeness requires the key. Actual credits arrive from upstream.
  usageExamples: [
    { label: "q2 5s 720p", facts: { credits: 0, duration: 5, resolution: "720p" } },
    { label: "q1 5s 1080p", facts: { credits: 0, duration: 5, resolution: "1080p" } },
    { label: "2.0 4s 360p", facts: { credits: 0, duration: 4, resolution: "360p" } },
    { label: "2.0 4s 720p", facts: { credits: 0, duration: 4, resolution: "720p" } },
    { label: "2.0 8s 720p", facts: { credits: 0, duration: 8, resolution: "720p" } },
  ],
  usageProfiles: [
    {
      models: [Q4_MODEL],
      schema: {
        credits: { type: "number", unit: "credit", max: Q4_MAX_CREDITS, pricingDisplay: "per_video_second", description: { en: "Billable usage credits", zh: "计费积分" } },
        billable_seconds: { type: "number", unit: "second", max: 16, description: { en: "Requested duration", zh: "请求时长" } },
        resolution: { enum: Object.keys(Q4_CREDITS_PER_SECOND), description: { en: "Resolution", zh: "分辨率" } },
        credits_actual: { type: "boolean", pricingDisplay: "audit", description: { en: "Final usage received", zh: "已收到实际用量" } },
      },
      examples: Object.entries(Q4_CREDITS_PER_SECOND).map(([resolution, rate]) => ({
        label: resolution, facts: { resolution, billable_seconds: 5, credits: 5 * rate, credits_actual: false },
      })),
    },
    {
      models: ["agent-mv-1.0"],
      schema: {
        audio_seconds: { type: "number", unit: "second", max: 900, description: { en: "MV generation", zh: "MV 生成" } },
        credits: { type: "number", unit: "credit", max: 30000, pricingDisplay: "per_video_second", description: { en: "Billable usage credits", zh: "计费积分" } },
        resolution: { enum: ["540p", "720p", "1080p"], description: { en: "Output resolution", zh: "输出分辨率" } },
        quality: { enum: ["standard", "high"], enumLabels: { standard: { en: "Standard", zh: "标准" }, high: { en: "High", zh: "高品质" } }, description: { en: "Generation quality", zh: "生成品质" } },
        lip_sync: { type: "boolean", pricingOptionsByResolution: { "540p": ["false"] }, description: { en: "Lip sync", zh: "对口型" } },
      },
      examples: [
        ["540p", false, 6, 6],
        ["720p", false, 8, 24],
        ["720p", true, 12, 28],
        ["1080p", false, 10, 29],
        ["1080p", true, 14, 33],
      ].flatMap(([resolution, lip_sync, standardRate, highRate]) => [
        { label: `${resolution} · standard · 60s`, facts: { audio_seconds: 60, credits: 60 * standardRate, resolution, quality: "standard", lip_sync } },
        { label: `${resolution} · high · 60s`, facts: { audio_seconds: 60, credits: 60 * highRate, resolution, quality: "high", lip_sync } },
      ]),
    },
    {
      models: ["agent-mv-2.0"],
      schema: {
        audio_seconds: { type: "number", unit: "second", max: 300, description: { en: "Billable MV seconds", zh: "MV 计价秒数" } },
        credits: { type: "number", unit: "credit", max: 30000, pricingDisplay: "per_video_second", description: { en: "Billable usage credits", zh: "计费积分" } },
        resolution: { enum: ["720p", "1080p"], description: { en: "Output resolution", zh: "输出分辨率" } },
        mode: {
          enum: ["perform", "sing", "sing_perform", "dance"],
          enumLabels: {
            perform: { en: "Performance", zh: "演绎" },
            sing: { en: "Singing", zh: "演唱" },
            sing_perform: { en: "Sing + performance", zh: "演唱 + 演绎" },
            dance: { en: "Dance", zh: "舞蹈" },
          },
          description: { en: "Generation mode", zh: "生成模式" },
        },
      },
      examples: [
        { label: "Performance · 720p · 60s", facts: { audio_seconds: 60, credits: 1260, resolution: "720p", mode: "perform" } },
        { label: "Singing · 720p · 60s", facts: { audio_seconds: 60, credits: 1440, resolution: "720p", mode: "sing" } },
        { label: "Sing + performance · 720p · 60s", facts: { audio_seconds: 60, credits: 1440, resolution: "720p", mode: "sing_perform" } },
        { label: "Dance · 720p · 60s", facts: { audio_seconds: 60, credits: 1440, resolution: "720p", mode: "dance" } },
        { label: "Performance · 1080p · 60s", facts: { audio_seconds: 60, credits: 1500, resolution: "1080p", mode: "perform" } },
        { label: "Singing · 1080p · 60s", facts: { audio_seconds: 60, credits: 1680, resolution: "1080p", mode: "sing" } },
        { label: "Sing + performance · 1080p · 60s", facts: { audio_seconds: 60, credits: 1680, resolution: "1080p", mode: "sing_perform" } },
        { label: "Dance · 1080p · 60s", facts: { audio_seconds: 60, credits: 1680, resolution: "1080p", mode: "dance" } },
      ],
    },
    {
      models: ["agent-explain-comic-1.0"],
      schema: {
        billable_seconds: { type: "number", unit: "second", max: 3600, description: { en: "Billable video time", zh: "视频计价时长" } },
        credits: { type: "number", unit: "credit", max: 208800, pricingDisplay: "per_video_second", description: { en: "Billable usage credits", zh: "计费积分" } },
        credits_actual: { type: "boolean", pricingDisplay: "audit", description: { en: "Whether credits came from completion usage", zh: "积分是否来自最终任务用量" } },
        script_characters: { type: "number", max: 20000000, description: { en: "Script characters", zh: "剧本字符数" } },
        resolution: { enum: ["720p", "1080p"], description: { en: "Output resolution", zh: "输出清晰度" } },
      },
      examples: [
        { label: "720p · standard", facts: { billable_seconds: 60, credits: 1200, credits_actual: false, script_characters: 1200, resolution: "720p" } },
        { label: "1080p · high", facts: { billable_seconds: 60, credits: 1500, credits_actual: false, script_characters: 1200, resolution: "1080p" } },
      ],
    },
    {
      models: ["agent-short-play-1.0"],
      schema: {
        billable_seconds: { type: "number", unit: "second", max: 3600, description: { en: "Billable video time", zh: "视频计价时长" } },
        credits: { type: "number", unit: "credit", max: 208800, pricingDisplay: "per_video_second", description: { en: "Billable usage credits", zh: "计费积分" } },
        credits_actual: { type: "boolean", pricingDisplay: "audit", description: { en: "Whether credits came from completion usage", zh: "积分是否来自最终任务用量" } },
        script_characters: { type: "number", max: 20000000, description: { en: "Script characters", zh: "剧本字符数" } },
        duration: { type: "number", max: 30, description: { en: "Requested duration, 0 means automatic", zh: "请求时长，0 表示自动规划" } },
        resolution: { enum: ["720p", "1080p"], description: { en: "Output resolution", zh: "输出清晰度" } },
      },
      examples: [
        { label: "720p · standard", facts: { billable_seconds: 60, credits: 1680, credits_actual: false, script_characters: 1200, duration: 0, resolution: "720p" } },
        { label: "1080p · high", facts: { billable_seconds: 60, credits: 3480, credits_actual: false, script_characters: 1200, duration: 0, resolution: "1080p" } },
      ],
    },
    {
      models: ["agent-video-replicate-1.0"],
      schema: {
        billable_seconds: { type: "number", unit: "second", max: 180, description: { en: "Generated video duration", zh: "生成视频时长" } },
        credits: { type: "number", unit: "credit", max: 3600, pricingDisplay: "per_video_second", description: { en: "Billable usage credits", zh: "计费积分" } },
        credits_actual: { type: "boolean", pricingDisplay: "audit", description: { en: "Whether credits came from final task usage", zh: "积分是否来自最终任务用量" } },
        resolution: { enum: ["540p", "720p", "1080p"], description: { en: "Output resolution", zh: "输出分辨率" } },
        quality: { enum: ["fast", "standard", "plus", "medium", "high"], pricingOptionsByResolution: REPLICATE_QUALITY_BY_RESOLUTION, description: { en: "Generation quality", zh: "生成质量" } },
      },
      examples: [
        { label: "540p · 10s", facts: { billable_seconds: 10, credits: 120, credits_actual: false, resolution: "540p", quality: "standard" } },
        { label: "720p · 10s", facts: { billable_seconds: 10, credits: 160, credits_actual: false, resolution: "720p", quality: "standard" } },
        { label: "1080p · 10s", facts: { billable_seconds: 10, credits: 200, credits_actual: false, resolution: "1080p", quality: "standard" } },
      ],
    },
    {
      models: ["agent-general-film-1.0"],
      schema: {
        billable_seconds: { type: "number", unit: "second", max: 180, description: { en: "Estimated billable video duration", zh: "预估计费视频时长" } },
        video_seconds: { type: "number", unit: "second", max: 180, description: { en: "Generated video duration", zh: "生成视频时长" } },
        compose_recorded: { type: "boolean", pricingDisplay: "audit", description: { en: "Whether the provider returned a successful composition record", zh: "上游是否回报成功合成记录，仅供审计" } },
        credits: { type: "number", unit: "credit", max: 7200, pricingDisplay: "per_video_second", description: { en: "Billable usage credits", zh: "计费积分" } },
        credits_actual: { type: "boolean", pricingDisplay: "audit", description: { en: "Whether usage is based on final task records", zh: "用量是否来自最终任务记录" } },
      },
      examples: [
        { label: "15s", facts: { billable_seconds: 15, video_seconds: 15, compose_recorded: false, credits: 600, credits_actual: false } },
      ],
    },
    {
      models: ["agent-ecommerce-ad-1.0"],
      schema: {
        credits: { type: "number", unit: "credit", max: 3600, pricingDisplay: "per_video_second", description: { en: "Billable usage credits", zh: "计费积分" } },
        billable_seconds: { type: "number", unit: "second", description: { en: "Billable seconds", zh: "计费秒数" } },
        resolution: { enum: ["1080p"], description: { en: "Resolution", zh: "分辨率" } },
      },
      examples: [{ label: "1080p", facts: { resolution: "1080p", billable_seconds: 15, credits: 600 } }],
    },
    {
      models: ["agent-drama-ad-1.0"],
      schema: {
        credits: { type: "number", unit: "credit", max: 2550, pricingDisplay: "per_video_second", description: { en: "Billable usage credits", zh: "计费积分" } },
        billable_seconds: { type: "number", unit: "second", description: { en: "Billable seconds", zh: "计费秒数" } },
        ad_tier: {
          enum: ["720p_standard", "720p_fast", "1080p_standard"],
          description: { en: "Resolution and mode", zh: "分辨率和模式" },
          enumLabels: {
            "720p_standard": { en: "720p · Standard", zh: "720p · 标准" },
            "720p_fast": { en: "720p · Fast", zh: "720p · 快速" },
            "1080p_standard": { en: "1080p · Standard", zh: "1080p · 标准" },
          },
        },
      },
      examples: ["720p_standard", "720p_fast", "1080p_standard"].map(tier => ({
        label: tier, facts: { ad_tier: tier, billable_seconds: 15, credits: 15 * ({ "720p_standard": 34, "720p_fast": 21, "1080p_standard": 85 }[tier]) },
      })),
    },
  ],
  protocols: [{ name: "openai_responses", supports: ["stream", "sync", "background"] }, "openai_video"],
  routes: [
    ...Object.keys(Q4_NATIVE_ACTIONS).map(path => ({
      method: "POST", path, type: "submit", models: [Q4_MODEL], decode: "create", render: "created",
    })),
    { method: "GET", path: "/ent/v2/tasks/:task_id/creations", type: "query", render: "status" },
  ],
};

const RESOLUTIONS = ["360p", "540p", "720p", "1080p"];
const MAX_VIDU_TASK_BODY_BYTES = 20 * 1024 * 1024;
const NARRATIVE_CREDITS_PER_SECOND = {
  "agent-explain-comic-1.0": { "720p": 20, "1080p": 25 },
  "agent-short-play-1.0": { "720p": 28, "1080p": 58 },
};
const VIDEO_REPLICATE_CREDITS_PER_SECOND = { "540p": 12, "720p": 16, "1080p": 20 };
const VIDEO_REPLICATE_RESERVATION_SECONDS = 60;
const MV_RESERVATION_SECONDS = 60;
const MV_STANDARD_RATE = { "540p": 6, "720p": 8, "1080p": 10 };
const MV_HIGH_RATE = { "540p": 6, "720p": 24, "1080p": 29 };
// The 1080p premium conversion uses the platform's existing MV pricing tiers.
const MV_PREMIUM_RATE = { "720p": { perform: 21, other: 24 }, "1080p": { perform: 25, other: 28 } };
const GENERAL_FILM_CREDITS_PER_SECOND = 40;
const MAX_NARRATIVE_BILLABLE_SECONDS = 3600;
const MAX_ONE_CLICK_VIDEO_SECONDS = 180;

function trimmed(value) {
  return String(value || "").trim();
}

function isQ2Model(model) {
  return String(model || "").indexOf("viduq2") === 0;
}

function defaultDuration(model) {
  if (model === "vidu2.0") return 4;
  return 5;
}

function defaultResolution(model) {
  if (isQ2Model(model)) return "720p";
  if (model === "vidu2.0") return "360p";
  return "1080p";
}

function normalizeResolution(value, model) {
  if (model === "viduq1") return "1080p";
  const raw = trimmed(value).toLowerCase();
  if (RESOLUTIONS.indexOf(raw) >= 0) return raw;
  const parts = raw.replace("*", "x").split("x");
  if (parts.length === 2) {
    const width = Number(parts[0]);
    const height = Number(parts[1]);
    if (width > 0 && height > 0) {
      const max = Math.max(width, height);
      if (max >= 1920) return "1080p";
      if (max >= 1280) return "720p";
      if (max >= 960) return "540p";
      return "360p";
    }
  }
  return defaultResolution(model);
}

function outboundDuration(req, model) {
  const n = Number(req && req.duration);
  if (Number.isFinite(n) && n > 0) return n;
  return defaultDuration(model);
}

function outboundResolution(req, model) {
  if (req && req.resolution) return normalizeResolution(req.resolution, model);
  const metadata = (req && req.metadata) || {};
  if (metadata.resolution) return normalizeResolution(metadata.resolution, model);
  if (req && req.size) return normalizeResolution(req.size, model);
  return defaultResolution(model);
}

function hasViduImages(req, hasInputReferenceFile) {
  if (hasInputReferenceFile) return true;
  if (Array.isArray(req && req.images) && req.images.length) return true;
  return Boolean(trimmed(req && req.input_reference) || trimmed(req && req.image));
}

function validateViduCombo(model, duration, resolution, hasImages) {
  if (model === "vidu2.0" && !hasImages) {
    throw new Error("vidu2.0 does not support text-to-video");
  }
  if (model === "viduq1") {
    if (duration !== undefined && Number(duration) !== 5) throw new Error("viduq1 duration must be 5");
    return;
  }
  if (model === "vidu2.0") {
    const n = duration === undefined ? 4 : Number(duration);
    if (n === 4) {
      if (["360p", "720p", "1080p"].indexOf(resolution) < 0) throw new Error("vidu2.0 duration 4 only allows resolution 360p, 720p, or 1080p");
      return;
    }
    if (n === 8) {
      if (resolution !== "720p") throw new Error("vidu2.0 duration 8 only allows resolution 720p");
      return;
    }
    throw new Error("vidu2.0 duration must be 4 or 8");
  }
  if (isQ2Model(model)) {
    if (duration === undefined) return;
    const n = Number(duration);
    if (!Number.isInteger(n) || n < 1 || n > 10) throw new Error("viduq2 duration must be between 1 and 10");
    return;
  }
  if (duration !== undefined) {
    const n = Number(duration);
    if (!Number.isInteger(n) || n <= 0 || n > 3600) throw new Error("seconds must be between 1 and 3600");
  }
}

function filePlaceholder(image) {
  if (!image || typeof image !== "object" || Array.isArray(image) || !image.__fileRef) return image;
  const placeholder = { __fileRef: image.__fileRef, encoding: image.encoding };
  if (image.mimeType) placeholder.mimeType = image.mimeType;
  if (image.maxBytes !== undefined && image.maxBytes !== null) placeholder.maxBytes = image.maxBytes;
  return placeholder;
}

function responsesInput(req) {
  const texts = [],
    images = [];
  const input = req.input;
  if (typeof input === "string") texts.push(input);
  else if (Array.isArray(input)) {
    for (const item of input) {
      if (typeof item === "string") {
        texts.push(item);
        continue;
      }
      if (!item || typeof item !== "object" || Array.isArray(item)) continue;
      const content = item.content === undefined ? [item] : Array.isArray(item.content) ? item.content : [item.content];
      for (const part of content) {
        if (typeof part === "string") {
          texts.push(part);
          continue;
        }
        if (!part || typeof part !== "object" || Array.isArray(part)) continue;
        if (["input_text", "text"].includes(part.type) && typeof part.text === "string") texts.push(part.text);
        if (["input_image", "image_url"].includes(part.type)) {
          let image = part.image_url;
          if (image && typeof image === "object") image = image.url;
          if (trimmed(image)) images.push(trimmed(image));
        }
      }
    }
  }
  return {
    prompt: texts
      .filter(function (text) {
        return trimmed(text);
      })
      .join("\n"),
    images: images,
  };
}

function responsesVideoText(ctx) {
  const artifact = ctx && ctx.artifacts && ctx.artifacts.video;
  const url = trimmed(artifact && artifact.url);
  if (!url) throw new Error("video artifact is unavailable");
  const escaped = url.replace(/&/g, "&amp;").replace(/"/g, "&quot;").replace(/</g, "&lt;").replace(/>/g, "&gt;");
  return '<video controls src="' + escaped + '"></video>';
}

function actionFor(req) {
  if (req.metadata && req.metadata.action) {
    const aliases = {
      generate: "image_to_video",
      textGenerate: "text_to_video",
      firstTailGenerate: "first_tail_to_video",
      referenceGenerate: "reference_to_video",
      remixGenerate: "remix",
    };
    return aliases[req.metadata.action] || req.metadata.action;
  }
  if (!req.images || req.images.length === 0) return "text_to_video";
  if (req.images.length === 2) return "first_tail_to_video";
  if (req.images.length > 2) return "reference_to_video";
  return "image_to_video";
}

function pathFor(action) {
  if (action === "image_to_video") return "/img2video";
  if (action === "first_tail_to_video") return "/start-end2video";
  if (action === "reference_to_video") return "/reference2video";
  return "/text2video";
}

function q4Media(items, field, limit, pattern) {
  if (items === undefined) return [];
  if (!Array.isArray(items) || items.length > limit) throw new Error(field + " must be an array of at most " + limit + " items");
  return items.map(item => {
    if (typeof item !== "string") throw new Error("invalid " + field + " item");
    if (pattern.test(item)) return item;
    return validatePublicURL(item, field);
  });
}

function q4Request(ctx, req) {
  const metadata = req.metadata ?? {};
  if (typeof metadata !== "object" || Array.isArray(metadata)) throw new Error("metadata must be an object");
  const options = { ...metadata, ...req };
  if (metadata.model !== undefined && metadata.model !== Q4_MODEL) throw new Error("cannot override Q4 model");
  if (options.videos !== undefined || options.video_url !== undefined || options.video_urls !== undefined) {
    throw new Error("Q4 accepts image and audio references only");
  }
  const duration = options.duration ?? options.seconds ?? 5;
  for (const value of [req.duration, req.seconds, metadata.duration, metadata.seconds]) {
    if (value !== undefined && value !== duration) throw new Error("duration and seconds must agree");
  }
  if (!Number.isInteger(duration) || duration < 3 || duration > 16) throw new Error("Q4 duration must be 3 to 16 seconds");
  const resolution = options.resolution ?? "720p";
  if (typeof resolution !== "string" || !Object.prototype.hasOwnProperty.call(Q4_CREDITS_PER_SECOND, resolution)) {
    throw new Error("unsupported Q4 resolution");
  }
  const images = q4Media(options.images, "images", 15, /^data:image\/(png|jpe?g|webp);base64,[A-Za-z0-9+/]+={0,2}$/i);
  const sounds = q4Media(options.sounds, "sounds", 3, /^data:(audio\/(mpeg|mp3)|video\/mp3);base64,[A-Za-z0-9+/]+={0,2}$/i);
  if (options.action !== undefined && (typeof options.action !== "string" || !options.action.trim())) {
    throw new Error("invalid Q4 action");
  }
  const requestedAction = options.action ?? (sounds.length ? "reference_to_video" : undefined);
  const action = actionFor({ images, metadata: { action: requestedAction } });
  const reference = action === "reference_to_video";
  const expectedImages = { text_to_video: 0, image_to_video: 1, first_tail_to_video: 2 };
  if (reference ? !images.length : images.length !== expectedImages[action]) {
    throw new Error("invalid Q4 action or image count");
  }
  if (!reference && sounds.length) throw new Error("sounds require reference_to_video");
  const body = { model: Q4_MODEL, duration, resolution };
  if (images.length) body.images = images;
  if (sounds.length) body.sounds = sounds;
  if (options.prompt !== undefined || action !== "image_to_video") {
    if (typeof options.prompt !== "string" || !options.prompt.trim() || [...options.prompt].length > 20000) throw new Error("invalid Q4 prompt");
    body.prompt = options.prompt;
  }
  if (reference || action === "text_to_video") {
    body.aspect_ratio = options.aspect_ratio ?? "16:9";
    if (!["16:9", "9:16", "1:1", "3:4", "4:3"].includes(body.aspect_ratio)) throw new Error("invalid Q4 aspect_ratio");
  } else if (options.aspect_ratio !== undefined) throw new Error("frame inputs determine the aspect ratio");
  if (options.is_rec !== undefined && action !== "image_to_video") throw new Error("is_rec requires image_to_video");
  for (const key of ["audio", "watermark", "is_rec"]) {
    if (options[key] === undefined) continue;
    if (typeof options[key] !== "boolean") throw new Error(key + " must be a boolean");
    body[key] = options[key];
  }
  if (options.seed !== undefined) {
    if (!Number.isSafeInteger(options.seed)) throw new Error("seed must be an integer");
    body.seed = options.seed;
  }
  if (options.wm_position !== undefined) {
    if (![1, 2, 3, 4].includes(options.wm_position)) throw new Error("invalid wm_position");
    body.wm_position = options.wm_position;
  }
  for (const key of ["wm_url", "callback_url"]) {
    if (options[key] !== undefined) body[key] = validatePublicURL(options[key], key);
  }
  if (options.payload !== undefined) {
    if (typeof options.payload !== "string" || [...options.payload].length > 1048576) throw new Error("invalid payload");
    body.payload = options.payload;
  }
  if (options.meta_data !== undefined) {
    if (typeof options.meta_data !== "string") throw new Error("meta_data must be a JSON string");
    JSON.parse(options.meta_data);
    body.meta_data = options.meta_data;
  }
  validateViduTaskBodySize(body);
  return {
    url: ctx.baseUrl + "/ent/v2" + pathFor(action), method: "POST",
    headers: { "Content-Type": "application/json", Accept: "application/json", Authorization: "Token " + ctx.apiKey },
    body, action,
    usageFacts: { resolution, billable_seconds: duration, credits: duration * Q4_CREDITS_PER_SECOND[resolution], credits_actual: false },
  };
}

function decodeQ4(ctx, req, model) {
  const request = { ...req, model };
  const input = responsesInput(req);
  if (!request.prompt && input.prompt) request.prompt = input.prompt;
  const image = req.image ?? req.input_reference;
  if (image !== undefined || input.images.length) {
    if (req.images !== undefined || req.metadata?.images !== undefined) throw new Error("specify images only once");
    request.images = image === undefined ? input.images : [image, ...input.images];
  }
  const { action } = q4Request(ctx, request);
  return { kind: "submit", model, action, requestBody: request };
}

function q4NativeState(task) {
  if (task.status === "SUCCESS") return "success";
  if (task.status === "FAILURE") return "failed";
  if (task.status === "IN_PROGRESS") return "processing";
  if (task.status === "QUEUED") return "queueing";
  const state = task.data?.state;
  return ["queueing", "processing"].includes(state) ? state : "created";
}

function validQ4Credits(credits) {
  return Number.isSafeInteger(credits) && credits >= 0 && credits <= Q4_MAX_CREDITS;
}

export const native = {
  create(ctx) {
    const req = ctx.body.value;
    const action = Q4_NATIVE_ACTIONS[ctx.path];
    if (!action || req.model !== Q4_MODEL) throw new Error("invalid Q4 route or model");
    if (req.action !== undefined || req.metadata !== undefined) throw new Error("use native Q4 fields and select the mode by path");
    const requestBody = { ...req, action };
    q4Request(ctx, requestBody);
    return { kind: "submit", model: Q4_MODEL, action, requestBody };
  },
  created(ctx, task) {
    const data = task.data || {};
    const result = {
      task_id: task.task_id, state: q4NativeState(task), model: task.model,
      created_at: data.created_at || new Date(task.created_at * 1000).toISOString(),
    };
    for (const field of ["prompt", "images", "sounds", "duration", "resolution", "seed", "watermark", "payload"]) {
      const value = data[field] ?? ctx.body.value[field];
      if (value !== undefined) result[field] = value;
    }
    if (validQ4Credits(data.credits)) result.credits = data.credits;
    return result;
  },
  status(_ctx, task) {
    const data = task.data || {};
    const state = q4NativeState(task);
    const result = {
      id: task.task_id, state, err_code: state === "failed" ? data.err_code || "task_failed" : "",
      payload: data.payload ?? "", creations: [],
    };
    if (validQ4Credits(data.credits)) result.credits = data.credits;
    if (state === "success" && Array.isArray(data.creations)) {
      result.creations = data.creations.map(creation => {
        const item = {};
        for (const field of ["id", "url", "cover_url", "watermarked_url"]) {
          if (typeof creation?.[field] === "string") item[field] = creation[field];
        }
        return item;
      });
    }
    return result;
  },
  error(_ctx, err) {
    return { code: err.code, message: err.message };
  },
};

function isAgentMv(model) {
  return model === "agent-mv-1.0" || model === "agent-mv-2.0";
}

function isNarrativeDrama(model) {
  return model === "agent-explain-comic-1.0" || model === "agent-short-play-1.0";
}

function isViduOneClick(model) {
  return model === "agent-video-replicate-1.0" || model === "agent-general-film-1.0";
}

function isVideoReplicate(model) {
  return model === "agent-video-replicate-1.0";
}

function isAdvertising(model) {
  return model === "agent-ecommerce-ad-1.0" || model === "agent-drama-ad-1.0";
}

function advertisingURLs(value, field, max) {
  const urls = typeof value === "string" && field === "images" ? [value] : value;
  if (!Array.isArray(urls) || !urls.length || urls.length > max) throw new Error("invalid " + field + " count");
  return urls.map(url => {
    if (typeof url !== "string" || /[\s\\]/.test(url)) throw new Error(field + " requires HTTP(S) URLs");
    return validatePublicURL(url, field);
  });
}

function advertisingRequest(ctx, req, model) {
  const drama = model === "agent-drama-ad-1.0";
  const duration = req.duration ?? req.seconds ?? (drama ? undefined : 15);
  if (!Number.isInteger(duration) || (drama
    ? !((duration >= 4 && duration <= 15) || [20, 25, 30].includes(duration))
    : duration < 8 || duration > 60)) throw new Error("unsupported ad duration");
  if (req.seconds !== undefined && req.seconds !== duration) throw new Error("seconds and duration must agree");
  const body = { duration, aspect_ratio: req.aspect_ratio ?? "16:9" };
  if (!(drama && body.aspect_ratio === "auto") && !(drama
    ? typeof body.aspect_ratio === "string" && /^[1-9]\d*:[1-9]\d*$/.test(body.aspect_ratio)
    : ["16:9", "9:16", "1:1"].includes(body.aspect_ratio))) throw new Error("invalid aspect_ratio");
  if (req.prompt !== undefined || drama) {
    if (typeof req.prompt !== "string" || (drama && !req.prompt.trim()) || [...req.prompt].length > 2000) throw new Error("invalid prompt");
    body.prompt = req.prompt;
  }
  if (!drama || req.images !== undefined) body.images = advertisingURLs(req.images, "images", drama ? Infinity : 7);
  for (const field of (drama ? ["watermark", "bgm"] : ["creative"])) {
    if (req[field] === undefined) continue;
    if (typeof req[field] !== "boolean") throw new Error(field + " must be a boolean");
    body[field] = req[field];
  }
  if (req.callback_url !== undefined) body.callback_url = validatePublicURL(req.callback_url, "callback_url");
  const facts = { billable_seconds: duration, credits_actual: false };
  if (drama) {
    const mode = req.mode ?? "standard";
    const resolution = req.resolution ?? "720p";
    if (!["standard", "fast"].includes(mode) || !["720p", "1080p"].includes(resolution) || (resolution === "1080p" && mode === "fast")) throw new Error("unsupported resolution and mode");
    body.template = mode === "fast" ? "short_drama_ads_fast" : "new_drama_ads";
    if (req.template !== undefined && req.template !== body.template) throw new Error("template must match mode");
    body.resolution = resolution;
    if (req.video_urls !== undefined) body.video_urls = advertisingURLs(req.video_urls, "video_urls", 1);
    if (req.wm_url !== undefined) body.wm_url = validatePublicURL(req.wm_url, "wm_url");
    if (req.wm_position !== undefined) {
      if (![1, 2, 3, 4].includes(req.wm_position)) throw new Error("invalid wm_position");
      body.wm_position = req.wm_position;
    }
    facts.ad_tier = resolution + "_" + mode;
    facts.credits_per_second = resolution === "1080p" ? 85 : mode === "fast" ? 21 : 34;
  } else {
    if (req.resolution !== undefined && req.resolution !== "1080p") throw new Error("ecommerce ads use 1080p");
    body.language = req.language ?? "zh";
    if (!["zh", "en"].includes(body.language)) throw new Error("invalid language");
    facts.resolution = "1080p";
    facts.credits_per_second = 40;
  }
  facts.credits = duration * facts.credits_per_second;
  validateViduTaskBodySize(body);
  return {
    url: ctx.baseUrl + (drama ? "/ent/v2/template" : "/ent/v2/ad-one-click"), method: "POST",
    headers: { "Content-Type": "application/json", Accept: "application/json", Authorization: (drama ? "Bearer " : "Token ") + ctx.apiKey },
    body, action: drama ? "drama_ad" : "ecommerce_ad", usageFacts: facts,
  };
}

function validatePublicURL(value, field) {
  const raw = trimmed(value);
  const match = raw.match(/^https?:\/\/([^/?#]+)(?:[/?#][^\s]*)?$/i);
  if (!match || !match[1] || match[1].includes("@")) {
    throw new Error(field + " must be an http or https URL");
  }
  return raw;
}

function urlList(value, field, min, max) {
  if (typeof value === "string") {
    if (min > 1) throw new Error(field + " must contain " + min + " to " + max + " URLs");
    return validatePublicURL(value, field);
  }
  if (!Array.isArray(value) || value.length < min || value.length > max) {
    throw new Error(field + " must contain " + min + " to " + max + " URLs");
  }
  return value.map(function (item) { return validatePublicURL(item, field); });
}

function videoReplicateRequest(ctx, req) {
  const videoURL = validatePublicURL(req.video_url, "video_url");
  const resolution = trimmed(req.resolution || "1080p").toLowerCase();
  const quality = trimmed(req.quality || "standard").toLowerCase();
  const aspectRatio = trimmed(req.aspect_ratio || "16:9");
  if (!Object.prototype.hasOwnProperty.call(REPLICATE_QUALITY_BY_RESOLUTION, resolution)) throw new Error("resolution must be 540p, 720p, or 1080p");
  if (!REPLICATE_QUALITY_BY_RESOLUTION[resolution].includes(quality)) throw new Error("quality is not supported for the selected resolution");
  if (!["1:1", "16:9", "9:16", "4:3", "3:4"].includes(aspectRatio)) throw new Error("aspect_ratio is not supported");
  const prompt = trimmed(req.prompt);
  if ([...prompt].length > 2000) throw new Error("prompt must be at most 2000 characters");
  const images = req.images === undefined || req.images === null ? undefined : urlList(req.images, "images", 1, 7);
  const body = {
    video_url: videoURL,
    resolution: resolution,
    quality: quality,
    aspect_ratio: aspectRatio,
    remove_audio: req.remove_audio === true,
  };
  if (images) body.images = images;
  if (prompt) body.prompt = prompt;
  if (trimmed(req.callback_url)) body.callback_url = validatePublicURL(req.callback_url, "callback_url");
  validateViduTaskBodySize(body);
  const creditsPerSecond = VIDEO_REPLICATE_CREDITS_PER_SECOND[resolution];
  return {
    url: ctx.baseUrl + "/ent/v2/trending-replicate",
    method: "POST",
    headers: { "Content-Type": "application/json", Accept: "application/json", Authorization: "Token " + ctx.apiKey },
    body: body,
    action: "trending_replicate",
    usageFacts: {
      billable_seconds: VIDEO_REPLICATE_RESERVATION_SECONDS,
      credits: VIDEO_REPLICATE_RESERVATION_SECONDS * creditsPerSecond,
      credits_actual: false,
      resolution: resolution,
      quality: quality,
    },
  };
}

function generalFilmRequest(ctx, req) {
  const images = urlList(req.images, "images", 1, 7);
  const duration = Number(req.duration);
  if (!Number.isInteger(duration) || duration < 10 || duration > MAX_ONE_CLICK_VIDEO_SECONDS) {
    throw new Error("duration must be an integer from 10 to 180");
  }
  const prompt = trimmed(req.prompt);
  if ([...prompt].length > 3000) throw new Error("prompt must be at most 3000 characters");
  const aspectRatio = trimmed(req.aspect_ratio || "16:9");
  if (!["1:1", "16:9", "9:16", "4:3", "3:4"].includes(aspectRatio)) throw new Error("aspect_ratio is not supported");
  const body = { images: images, duration: duration, aspect_ratio: aspectRatio };
  if (prompt) body.prompt = prompt;
  if (trimmed(req.callback_url)) body.callback_url = validatePublicURL(req.callback_url, "callback_url");
  if (req.payload !== undefined && req.payload !== null) {
    if (typeof req.payload !== "string" || [...req.payload].length > 1048576) throw new Error("payload must be a string of at most 1048576 characters");
    body.payload = req.payload;
  }
  validateViduTaskBodySize(body);
  return {
    url: ctx.baseUrl + "/ent/v2/one-click/general_one_click",
    method: "POST",
    headers: { "Content-Type": "application/json", Accept: "application/json", Authorization: "Token " + ctx.apiKey },
    body: body,
    action: "general_film",
    usageFacts: {
      billable_seconds: duration,
      video_seconds: duration,
      credits: duration * GENERAL_FILM_CREDITS_PER_SECOND,
      credits_actual: false,
      aspect_ratio: aspectRatio,
    },
  };
}

function oneClickRequest(ctx, req, model) {
  return isVideoReplicate(model) ? videoReplicateRequest(ctx, req) : generalFilmRequest(ctx, req);
}

function taskRecords(body) {
  const root = body && body.data && typeof body.data === "object" ? body.data : body || {};
  const records = Array.isArray(root.job_records) ? root.job_records : [];
  const jobs = [];
  for (const record of records) {
    if (Array.isArray(record.jobs)) jobs.push.apply(jobs, record.jobs);
    else jobs.push(record);
  }
  return jobs;
}

function successfulJob(job) {
  const state = String(job && (job.state || job.status || job.job_state) || "").toLowerCase();
  return state === "success" || state === "succeeded" || state === "completed";
}

function firstSuccessfulCompositionURL(body) {
  const jobs = taskRecords(body);
  for (const job of jobs) {
    const type = String(job && (job.job_type || job.type || job.action) || "").toLowerCase();
    if (!successfulJob(job) || !type.includes("compose")) continue;
    const result = job.result && typeof job.result === "object" ? job.result : {};
    const output = job.output && typeof job.output === "object" ? job.output : {};
    const url = trimmed(job.signed_url || job.video_url || job.url || result.signed_url || result.url || output.signed_url || output.url);
    if (url) return url;
  }
  return "";
}

function successfulGeneratedSeconds(body) {
  const jobs = taskRecords(body);
  let found = false;
  let seconds = 0;
  for (const job of jobs) {
    const type = String(job && (job.job_type || job.type || job.action) || "").toLowerCase();
    if (!successfulJob(job) || !(type.includes("generate") || type.includes("video"))) continue;
    const input = job.mv_generate_video_input && typeof job.mv_generate_video_input === "object" ? job.mv_generate_video_input : {};
    const jobInput = job.input && typeof job.input === "object" ? job.input : {};
    const duration = Number(input.duration ?? jobInput.duration ?? job.duration);
    if (!Number.isFinite(duration) || duration <= 0) continue;
    found = true;
    seconds += duration;
  }
  return found ? seconds : null;
}

function successfulCompositionCount(body) {
  let count = 0;
  for (const job of taskRecords(body)) {
    const type = String(job && (job.job_type || job.type || job.action) || "").toLowerCase();
    if (successfulJob(job) && type.includes("compose")) count += 1;
  }
  return count;
}

function narrativeDramaInput(req) {
  const metadata = req.metadata && typeof req.metadata === "object" && !Array.isArray(req.metadata) ? req.metadata : {};
  const read = function (key, fallback) {
    if (key === "duration" && req[key] === 0 && metadata[key] !== undefined && metadata[key] !== null) return metadata[key];
    if (req[key] !== undefined && req[key] !== null) return req[key];
    if (metadata[key] !== undefined && metadata[key] !== null) return metadata[key];
    return fallback;
  };
  return {
    script_name: read("script_name", ""),
    script_content: read("script_content", ""),
    assets: read("assets", []),
    resolution: read("resolution", req.size || "720p"),
    aspect_ratio: read("aspect_ratio", "9:16"),
    style: read("style", ""),
    quality: read("quality", ""),
    duration: read("duration", 0),
    upload_image_url: read("upload_image_url", ""),
    placement: read("placement", "upload"),
    language: read("language", "zh"),
    tts_speed: read("tts_speed", 1.1),
    enable_lipsync: read("enable_lipsync", true),
    comic_bgm: read("comic_bgm", ""),
    add_subtitle: read("add_subtitle", false),
    subtitle_type: read("subtitle_type", ""),
    callback_url: read("callback_url", ""),
  };
}

function utf8ByteLength(value) {
  let bytes = 0;
  for (const character of value) {
    const codePoint = character.codePointAt(0);
    if (codePoint <= 0x7f) bytes += 1;
    else if (codePoint <= 0x7ff) bytes += 2;
    else if (codePoint <= 0xffff) bytes += 3;
    else bytes += 4;
  }
  return bytes;
}

function validateViduTaskBodySize(body) {
  const serialized = JSON.stringify(body).replace(/[<>&\u2028\u2029]/g, function (character) {
    const codePoint = character.codePointAt(0).toString(16).padStart(4, "0");
    return "\\u" + codePoint;
  });
  if (utf8ByteLength(serialized) > MAX_VIDU_TASK_BODY_BYTES) {
    throw new Error("request body must not exceed 20 MiB");
  }
}

function narrativeDramaRequest(ctx, req, model) {
  const shortPlay = model === "agent-short-play-1.0";
  const input = narrativeDramaInput(req);
  const scriptName = trimmed(input.script_name);
  const scriptContent = typeof input.script_content === "string" ? input.script_content : "";
  const scriptCharacters = [...scriptContent].length;
  const resolution = trimmed(input.resolution).toLowerCase();
  const aspectRatio = trimmed(input.aspect_ratio);
  const requestedQuality = trimmed(input.quality).toLowerCase();
  if (!scriptName || [...scriptName].length > 20) throw new Error("script_name is required and must be at most 20 characters");
  if (!trimmed(scriptContent) || scriptCharacters > 20000000) throw new Error("script_content is required and must be at most 20000000 characters");
  if (!Array.isArray(input.assets) || input.assets.length > 14) throw new Error("assets must contain at most 14 items");
  for (const asset of input.assets) {
    if (!asset || typeof asset !== "object" || Array.isArray(asset)) throw new Error("each asset must be an object");
    if (!trimmed(asset.id) || !["character", "scene", "tool"].includes(trimmed(asset.type))) throw new Error("each asset requires an id and a supported type");
    if (!trimmed(asset.name) || [...trimmed(asset.name)].length > 30) throw new Error("each asset name must be at most 30 characters");
  }
  if (!["720p", "1080p"].includes(resolution)) throw new Error("resolution must be 720p or 1080p");
  if (!["16:9", "9:16", "4:3", "3:4"].includes(aspectRatio)) throw new Error("aspect_ratio must be 16:9, 9:16, 4:3, or 3:4");
  const quality = resolution === "1080p" ? "high" : "standard";
  if (requestedQuality && requestedQuality !== quality) {
    throw new Error("quality must match resolution: 720p uses standard and 1080p uses high");
  }
  if ([...String(input.style || "")].length > 30) throw new Error("style must be at most 30 characters");

  const body = {
    script_name: scriptName,
    script_content: scriptContent,
    assets: input.assets,
    resolution: resolution,
    aspect_ratio: aspectRatio,
    style: trimmed(input.style) || "真人写实",
    quality: quality,
  };
  let duration = 0;
  if (shortPlay) {
    duration = Number(input.duration);
    if (!Number.isInteger(duration) || (duration !== 0 && (duration < 2 || duration > 30))) {
      throw new Error("duration must be 0 for automatic planning or an integer from 2 to 30");
    }
    const placement = trimmed(input.placement || "upload");
    if (!["upload", "panorama", "step"].includes(placement)) throw new Error("placement must be upload, panorama, or step");
    body.duration = duration;
    body.placement = placement;
    if (trimmed(input.upload_image_url)) body.upload_image_url = input.upload_image_url;
  } else {
    const language = trimmed(input.language || "zh");
    const ttsSpeed = Number(input.tts_speed);
    if (!["zh", "en"].includes(language)) throw new Error("language must be zh or en");
    if (!Number.isFinite(ttsSpeed) || ttsSpeed < 1 || ttsSpeed > 1.5) throw new Error("tts_speed must be between 1 and 1.5");
    body.language = language;
    body.tts_speed = ttsSpeed;
    body.enable_lipsync = input.enable_lipsync === true;
    body.add_subtitle = input.add_subtitle === true;
    if (trimmed(input.comic_bgm)) body.comic_bgm = input.comic_bgm;
    if (trimmed(input.subtitle_type)) body.subtitle_type = input.subtitle_type;
  }
  if (trimmed(input.callback_url)) body.callback_url = input.callback_url;
  validateViduTaskBodySize(body);

  const estimatedSeconds = estimateNarrativeDurationSeconds(scriptCharacters, duration);
  const creditsPerSecond = narrativeCreditsPerSecond(model, resolution);
  return {
    url: ctx.baseUrl + (shortPlay ? "/ent/v1/short-play/tasks" : "/ent/v1/explain-comic/tasks"),
    method: "POST",
    headers: { "Content-Type": "application/json", Accept: "application/json", Authorization: (shortPlay ? "Bearer " : "Token ") + ctx.apiKey },
    body: body,
    action: shortPlay ? "short_play" : "explain_comic",
    usageFacts: {
      billable_seconds: estimatedSeconds,
      credits: estimatedSeconds * creditsPerSecond,
      credits_actual: false,
      script_characters: scriptCharacters,
      resolution: resolution,
      aspect_ratio: aspectRatio,
      ...(shortPlay ? { duration: duration } : {}),
    },
  };
}

function isNarrativeShortPlay(model) {
  return model === "agent-short-play-1.0";
}

function narrativeCreditsPerSecond(model, resolution) {
  return NARRATIVE_CREDITS_PER_SECOND[model]?.[resolution] || 0;
}

function estimateNarrativeDurationSeconds(scriptCharacters, requestedDuration) {
  if (requestedDuration > 0) return Math.min(requestedDuration, MAX_NARRATIVE_BILLABLE_SECONDS);
  // Vidu's short-play guidance estimates roughly 400 script characters per minute.
  // This estimate is only used for the initial reservation. Completion billing
  // replaces it with actual credits converted using the model/resolution rate.
  return Math.min(
    Math.max(1, Math.ceil((scriptCharacters * 60) / 400)),
    MAX_NARRATIVE_BILLABLE_SECONDS
  );
}

function mvPricingRate(model, facts, highQuality) {
  if (model === "agent-mv-2.0") {
    const tier = MV_PREMIUM_RATE[facts.resolution];
    if (!tier || !["perform", "sing", "sing_perform", "dance"].includes(facts.mode)) return null;
    return facts.mode === "perform" ? tier.perform : tier.other;
  }
  const base = (highQuality ? MV_HIGH_RATE : MV_STANDARD_RATE)[facts.resolution];
  if (typeof base !== "number" || typeof facts.lip_sync !== "boolean") return null;
  return base + (facts.lip_sync ? 4 : 0);
}

function agentMvRequest(ctx, req, model) {
  const premium = model === "agent-mv-2.0";
  const resolution = trimmed(req.resolution || "720p").toLowerCase();
  const mode = trimmed(req.mode || "perform");
  const quality = trimmed(req.quality ?? "standard").toLowerCase();
  if (!premium && !["standard", "high"].includes(quality)) throw new Error("quality must be standard or high");
  if (!premium && req.lip_sync !== undefined && typeof req.lip_sync !== "boolean") throw new Error("lip_sync must be a boolean");
  if (premium && !["720p", "1080p"].includes(resolution)) throw new Error("agent-mv-2.0 resolution must be 720p or 1080p");
  if (!premium && !["540p", "720p", "1080p"].includes(resolution)) throw new Error("agent-mv-1.0 resolution must be 540p, 720p, or 1080p");
  if (!premium && req.lip_sync === true && resolution === "540p") throw new Error("lip sync is not supported at 540p");
  if (premium && !["perform", "sing", "sing_perform", "dance"].includes(mode)) throw new Error("invalid premium MV mode");
  const images = Array.isArray(req.images) ? req.images.map(filePlaceholder) : [];
  const lipRefs = Array.isArray(req.lip_ref_urls) ? req.lip_ref_urls.map(filePlaceholder) : [];
  if (!trimmed(req.audio_url)) throw new Error("audio_url is required");
  if (images.length > (premium ? 6 : 7)) throw new Error("too many reference images");
  if (premium && ["sing", "sing_perform"].includes(mode) && (lipRefs.length < 1 || lipRefs.length > 2)) {
    throw new Error("sing and sing_perform require one or two lip_ref_urls");
  }
  if (premium && ["perform", "dance"].includes(mode) && lipRefs.length > 0) {
    throw new Error("lip_ref_urls are not allowed for perform or dance mode");
  }
  if (premium && ["perform", "dance"].includes(mode) && images.length === 0) {
    throw new Error("perform and dance modes require reference images");
  }
  if (!premium && images.length === 0) throw new Error("agent-mv-1.0 requires at least one image");
  if (premium && images.length > 6) throw new Error("agent-mv-2.0 supports up to six images");

  const body = Object.assign({}, req, {
    audio_url: req.audio_url,
    resolution: resolution,
    images: images,
  });
  delete body.model;
  delete body.audio_seconds;
  if (premium) {
    body.premium_mv_mode = mode;
    if (lipRefs.length) body.lip_ref_urls = lipRefs;
    else delete body.lip_ref_urls;
    delete body.mode;
    delete body.lip_sync;
  } else {
    body.lip_sync = req.lip_sync === true;
    body.quality = quality;
    delete body.mode;
    delete body.lip_ref_urls;
  }
  const facts = premium ? { resolution, mode } : { resolution, lip_sync: body.lip_sync };
  if (!premium) facts.quality = quality;
  const baseRate = mvPricingRate(model, facts, false);
  const reservationRate = mvPricingRate(model, facts, !premium && quality === "high");
  // Older pricing expressions already charge audio_seconds at the standard tier's sale price.
  facts.audio_seconds = MV_RESERVATION_SECONDS * reservationRate / baseRate;
  facts.credits = MV_RESERVATION_SECONDS * reservationRate;
  facts.mv_base_credits_per_second = baseRate;
  facts.credits_actual = false;
  return {
    url: ctx.baseUrl + (premium ? "/ent/v2/one-click/premium_mv" : "/ent/v2/one-click/mv"),
    method: "POST",
    headers: { "Content-Type": "application/json", Accept: "application/json", Authorization: "Token " + ctx.apiKey },
    body: body,
    action: premium ? "premium_mv" : "one_click_mv",
    usageFacts: facts,
  };
}

export function buildSubmitRequest(ctx) {
  const req = ctx.requestBody;
  const requestedModel = ctx.upstreamModel || req.model;
  if (requestedModel === Q4_MODEL) return q4Request(ctx, req);
  if (trimmed(req.metadata?.model).toLowerCase() === Q4_MODEL) throw new Error("cannot select Q4 via metadata");
  if (isAdvertising(requestedModel)) return advertisingRequest(ctx, req, requestedModel);
  if (isAgentMv(requestedModel)) return agentMvRequest(ctx, req, requestedModel);
  if (isNarrativeDrama(requestedModel)) return narrativeDramaRequest(ctx, req, requestedModel);
  if (isViduOneClick(requestedModel)) return oneClickRequest(ctx, req, requestedModel);
  const action = actionFor(req);
  const metadata = req.metadata || {};
  let model = ctx.upstreamModel || "viduq1";
  if (action === "reference_to_video" && model.includes("viduq2")) model = "viduq2";
  const images = Array.isArray(req.images) ? req.images.map(filePlaceholder) : null;
  const body = Object.assign(
    {
      model: model,
      images: images,
      prompt: req.prompt || null,
      duration: outboundDuration(req, model),
      resolution: outboundResolution(req, model),
      movement_amplitude: "auto",
    },
    metadata
  );
  delete body.action;
  if (!body.prompt) delete body.prompt;
  if (!body.bgm) delete body.bgm;
  if (Array.isArray(body.images)) body.images = body.images.map(filePlaceholder);
  return {
    url: ctx.baseUrl + "/ent/v2" + pathFor(action),
    method: "POST",
    headers: { "Content-Type": "application/json", Accept: "application/json", Authorization: "Token " + ctx.apiKey },
    body: body,
    action: action,
  };
}

export function parseSubmitResponse(ctx, resp) {
  if (!resp.body) throw new Error("task failed");
  const payload = resp.body.data && typeof resp.body.data === "object" ? resp.body.data : resp.body;
  if (String(payload.state || "").toLowerCase() === "failed") throw new Error("task failed");
  const taskId = payload.task_id || payload.id;
  if (!taskId) throw new Error("missing task_id");
  return { taskId: taskId, taskData: resp.body };
}

export function extractUsage(ctx) {
  if (ctx.usagePurpose === "billing_ratios") return null;
  const req = ctx.requestBody || {};
  const model = ctx.upstreamModel || req.model;
  if (model === Q4_MODEL) return q4Request(ctx, req).usageFacts;
  if (isAdvertising(model)) return advertisingRequest(ctx, req, model).usageFacts;
  if (isAgentMv(model)) {
    const built = agentMvRequest({ baseUrl: "", apiKey: "" }, req, model);
    return built.usageFacts;
  }
  if (isNarrativeDrama(model)) return narrativeDramaRequest({ baseUrl: "", apiKey: "" }, req, model).usageFacts;
  if (isViduOneClick(model)) return oneClickRequest({ baseUrl: "", apiKey: "" }, req, model).usageFacts;
  return { duration: outboundDuration(req, model), resolution: outboundResolution(req, model) };
}

export function buildQueryRequest(ctx) {
  const model = ctx.upstreamModel || ctx.model;
  if (model === Q4_MODEL || isVideoReplicate(model) || isAdvertising(model)) {
    return {
      url: ctx.baseUrl + "/ent/v2/tasks/" + encodeURIComponent(ctx.taskId) + "/creations",
      method: "GET",
      headers: { Accept: "application/json", Authorization: "Token " + ctx.apiKey },
    };
  }
  if (model === "agent-general-film-1.0") {
    return {
      url: ctx.baseUrl + "/ent/v2/one-click/general_one_click/" + encodeURIComponent(ctx.taskId),
      method: "GET",
      headers: { Accept: "application/json", Authorization: "Token " + ctx.apiKey },
    };
  }
  if (isNarrativeDrama(model)) {
    const taskPath = isNarrativeShortPlay(model) ? "/ent/v1/short-play/tasks/" + encodeURIComponent(ctx.taskId) : "/ent/v2/tasks/" + encodeURIComponent(ctx.taskId) + "/creations";
    return {
      url: ctx.baseUrl + taskPath,
      method: "GET",
      headers: { Accept: "application/json", Authorization: (isNarrativeShortPlay(model) ? "Bearer " : "Token ") + ctx.apiKey },
    };
  }
  return {
    url: ctx.baseUrl + "/ent/v2/tasks/" + ctx.taskId + "/creations",
    method: "GET",
    headers: { Accept: "application/json", Authorization: "Token " + ctx.apiKey },
  };
}

function isCreditPricedSolution(model) {
  return model === Q4_MODEL || isAgentMv(model) || isNarrativeDrama(model) || isViduOneClick(model) || isAdvertising(model);
}

export function parseTaskResult(ctx, body) {
  const result = parseVideoTaskStatus(ctx, body);
  if (result.status === "SUCCESS" && isCreditPricedSolution(ctx.upstreamModel || ctx.model)) {
    result.state = { billing: extractUsageOnComplete(ctx, result, body) || { reconciliation_pending: true } };
  }
  return result;
}

function parseVideoTaskStatus(ctx, body) {
  if (isNarrativeShortPlay(ctx.upstreamModel || ctx.model)) {
    const task = body && body.task && typeof body.task === "object" ? body.task : {};
    const meta = task.meta && typeof task.meta === "object" ? task.meta : {};
    const derived = body && body.derived_data && typeof body.derived_data === "object" ? body.derived_data : {};
    const state = String(meta.state || body.state || "").toLowerCase();
    const statuses = { created: "SUBMITTED", queueing: "SUBMITTED", processing: "IN_PROGRESS", success: "SUCCESS", failed: "FAILURE" };
    const result = { status: statuses[state] || "UNKNOWN", reason: state === "failed" ? meta.err_msg || meta.err_code || "task failed" : "" };
    const url = trimmed(derived.signed_final_video_url || derived.signed_final_watermarked_video_url);
    if (url) result.url = url;
    return result;
  }
  if (isViduOneClick(ctx.upstreamModel || ctx.model)) {
    const data = body && body.data && typeof body.data === "object" ? body.data : body;
    const compositionURL = firstSuccessfulCompositionURL(data);
    let state = String(data.state || data.status || "").toLowerCase();
    if (!state && compositionURL) state = "success";
    const statuses = {
      created: "SUBMITTED", queueing: "SUBMITTED", queued: "SUBMITTED",
      processing: "IN_PROGRESS", running: "IN_PROGRESS", success: "SUCCESS", succeeded: "SUCCESS", completed: "SUCCESS",
      failed: "FAILURE", failure: "FAILURE", canceled: "FAILURE", cancelled: "FAILURE",
    };
    const result = { status: statuses[state] || "UNKNOWN", reason: state === "failed" || state === "failure" ? data.err_msg || data.err_code || data.error || "task failed" : "" };
    const creations = Array.isArray(data.creations) ? data.creations : [];
    const url = trimmed(data.signed_url || data.signed_video_url || data.video_url || data.url || (creations[0] && creations[0].url) || firstSuccessfulCompositionURL(data));
    if (url) result.url = url;
    return result;
  }
  const statuses = { created: "SUBMITTED", queueing: "SUBMITTED", processing: "IN_PROGRESS", success: "SUCCESS", failed: "FAILURE" };
  const status = statuses[body.state];
  if (!status) return { status: "UNKNOWN", reason: "unknown task state: " + String(body.state || "") };
  const url = body.creations && body.creations.length ? body.creations[0].url || "" : "";
  const result = { status: status, reason: body.state === "failed" ? body.err_code || "" : "" };
  if ((ctx.upstreamModel || ctx.model) === Q4_MODEL || isAdvertising(ctx.upstreamModel || ctx.model)) {
    if (status === "IN_PROGRESS" && Number.isInteger(body.progress) && body.progress >= 0 && body.progress <= 100) result.progress = body.progress + "%";
    if (status === "FAILURE") result.reason = body.err_msg || result.reason || "task failed";

  }
  if (url) result.url = url;
  return result;
}

function artifactData(ctx) {
  const data = (ctx && ctx.data) || {};
  if (data.data && typeof data.data === "object" && data.data.task_id && Object.prototype.hasOwnProperty.call(data.data, "data")) return data.data.data || {};
  return data;
}

function artifactVideoURL(ctx) {
  const data = artifactData(ctx);
  const dataObject = data.data && typeof data.data === "object" ? data.data : data;
  const creations = Array.isArray(dataObject.creations) ? dataObject.creations : [];
  const oneClickURL = trimmed(dataObject.signed_url || dataObject.signed_video_url || dataObject.video_url || dataObject.url || (creations[0] && creations[0].url) || firstSuccessfulCompositionURL(dataObject));
  if (oneClickURL) return oneClickURL;
  const derived = data.derived_data && typeof data.derived_data === "object" ? data.derived_data : {};
  const shortPlayURL = trimmed(derived.signed_final_video_url || derived.signed_final_watermarked_video_url);
  if (shortPlayURL) return shortPlayURL;
  const legacyCreations = data.creations;
  return Array.isArray(legacyCreations) && legacyCreations.length ? String(legacyCreations[0].url || "").trim() : "";
}

export function listArtifacts(task) {
  return task.status === "SUCCESS" && artifactVideoURL(task) ? [{ key: "video", type: "video" }] : [];
}

export function buildContentRequest(ctx) {
  if (ctx.artifactKey !== "video") throw new Error("artifact_not_found");
  const url = artifactVideoURL(ctx);
  if (!url) throw new Error("artifact_not_found");
  return { url: url, method: ctx.clientRequest.method, credentialless: true };
}

function advertisingCompletionUsage(ctx, body) {
  const rate = ctx.billingUsageFacts?.credits_per_second;
  if (body.state !== "success" || !Number.isSafeInteger(body.credits) || body.credits < 0 || !Number.isFinite(rate) || rate <= 0) return null;
  const seconds = body.credits / rate;
  if (seconds > 3600) return null;
  return { credits: body.credits, credits_actual: true, billable_seconds: seconds };
}

export function extractUsageOnComplete(ctx, taskResult, body) {
  const model = ctx && (ctx.upstreamModel || ctx.model);
  const usage = completedVideoUsage(ctx, taskResult, body, model);
  if (usage === null && taskResult?.status === "SUCCESS" && isCreditPricedSolution(model)) {
    return { reconciliation_pending: true };
  }
  return usage;
}

function completedVideoUsage(ctx, taskResult, body, model) {
  if (!body) return null;
  if (model === Q4_MODEL) {
    if (body.state !== "success") return null;
    if (!validQ4Credits(body.credits)) {
      return { reconciliation_pending: true };
    }
    return { credits: body.credits, credits_actual: true };
  }
  if (isAdvertising(model)) {
    if (body.state !== "success") return null;
    return advertisingCompletionUsage(ctx, body) || { reconciliation_pending: true };
  }
  if (model === "agent-general-film-1.0") {
    const root = body.data && typeof body.data === "object" ? body.data : body;
    const credits = root.credits;
    if (
      !Number.isSafeInteger(credits) ||
      credits < 0 ||
      credits > MAX_ONE_CLICK_VIDEO_SECONDS * GENERAL_FILM_CREDITS_PER_SECOND
    ) {
      return null;
    }
    const generatedSeconds = successfulGeneratedSeconds(body);
    const composeCount = successfulCompositionCount(body);
    if (generatedSeconds !== null && generatedSeconds > MAX_ONE_CLICK_VIDEO_SECONDS) return null;
    const usage = { billable_seconds: credits / GENERAL_FILM_CREDITS_PER_SECOND, credits: credits, credits_actual: true };
    if (generatedSeconds !== null) usage.video_seconds = generatedSeconds;
    if (composeCount > 0) usage.compose_recorded = true;
    return usage;
  }
  const root = body.data && typeof body.data === "object" ? body.data : body;
  const derived = root.derived_data && typeof root.derived_data === "object" ? root.derived_data : {};
  const creditsValue = root.credits ?? derived.deducted_credits;
  if (isAgentMv(model)) {
    if (typeof creditsValue !== "number" || !Number.isSafeInteger(creditsValue) || creditsValue < 0) return null;
    const facts = ctx.billingUsageFacts || taskResult?.usage_facts || {};
    // Tasks created before the rate was snapshotted still have their original tier selectors.
    const baseRate = facts.mv_base_credits_per_second ?? mvPricingRate(model, facts, false);
    const maxRate = mvPricingRate(model, facts, true);
    if (!Number.isFinite(baseRate) || baseRate <= 0 || !maxRate || creditsValue > 300 * maxRate) return null;
    return { audio_seconds: creditsValue / baseRate, credits: creditsValue, credits_actual: true };
  }
  if (creditsValue === undefined || creditsValue === null) return null;
  if (isCreditPricedSolution(model) && !Number.isSafeInteger(creditsValue)) return null;
  const credits = Number(creditsValue);
  if (!Number.isFinite(credits) || credits < 0) return null;
  if (isVideoReplicate(model)) {
    const originalFacts = ctx.billingUsageFacts || taskResult?.usage_facts || {};
    const creditsPerSecond = VIDEO_REPLICATE_CREDITS_PER_SECOND[String(originalFacts.resolution || "").toLowerCase()];
    if (!creditsPerSecond) return null;
    const billableSeconds = credits / creditsPerSecond;
    if (!Number.isFinite(billableSeconds) || billableSeconds > MAX_ONE_CLICK_VIDEO_SECONDS) return null;
    return { credits: credits, credits_actual: true, billable_seconds: billableSeconds };
  }
  if (!NARRATIVE_CREDITS_PER_SECOND[model]) return { credits: credits };
  const originalFacts = ctx.billingUsageFacts || taskResult?.usage_facts || {};
  const resolution = String(originalFacts.resolution || "").toLowerCase();
  const creditsPerSecond = narrativeCreditsPerSecond(model, resolution);
  if (!creditsPerSecond) return null;
  const billableSeconds = credits / creditsPerSecond;
  if (!Number.isFinite(billableSeconds) || billableSeconds > MAX_NARRATIVE_BILLABLE_SECONDS) return null;
  return { credits: credits, credits_actual: true, billable_seconds: billableSeconds };
}

export const protocols = {
  openai_responses: {
    decodeRequest: function (ctx) {
      if (!ctx.body || ctx.body.kind !== "json") throw new Error("JSON body required");
      const req = ctx.body.value;
      if (!req || typeof req !== "object" || Array.isArray(req)) throw new Error("request body must be an object");
      const model = trimmed(req.model);
      if (!model) throw new Error("model is required");
      if (req.input !== undefined && typeof req.input !== "string" && !Array.isArray(req.input)) throw new Error("input must be a string or array");
      if ((ctx.upstreamModel || model) === Q4_MODEL) return decodeQ4(ctx, req, model);
      if (isAdvertising(ctx.upstreamModel || model)) {
        const input = responsesInput(req);
        const requestBody = Object.assign({}, req);
        if (req.prompt === undefined && input.prompt) requestBody.prompt = input.prompt;
        if (req.images === undefined && input.images.length) requestBody.images = input.images;
        const built = advertisingRequest(ctx, requestBody, ctx.upstreamModel || model);
        return { kind: "submit", model, action: built.action, requestBody };
      }
      if (req.images !== undefined && !Array.isArray(req.images) && !(isViduOneClick(model) && typeof req.images === "string")) throw new Error("images must be an array");
      if (req.metadata !== undefined && (!req.metadata || typeof req.metadata !== "object" || Array.isArray(req.metadata)))
        throw new Error("metadata must be an object");
      if (isAgentMv(model)) {
        const requestBody = Object.assign({}, req, { model: model });
        delete requestBody.audio_seconds;
        const responseInput = responsesInput(req);
        if (!requestBody.prompt && responseInput.prompt) requestBody.prompt = responseInput.prompt;
        if (!Array.isArray(requestBody.images) && responseInput.images.length) requestBody.images = responseInput.images;
        agentMvRequest({ baseUrl: "", apiKey: "" }, requestBody, model);
        return { kind: "submit", model: model, action: model === "agent-mv-2.0" ? "premium_mv" : "one_click_mv", requestBody: requestBody };
      }
      if (isViduOneClick(model)) {
        const requestBody = Object.assign({}, req, { model: model });
        oneClickRequest({ baseUrl: "", apiKey: "" }, requestBody, model);
        return { kind: "submit", model: model, action: model === "agent-video-replicate-1.0" ? "trending_replicate" : "general_film", requestBody: requestBody };
      }
      if (isNarrativeDrama(model)) {
        const requestBody = Object.assign({}, req, { model: model });
        narrativeDramaRequest({ baseUrl: "", apiKey: "" }, requestBody, model);
        return { kind: "submit", model: model, action: model === "agent-short-play-1.0" ? "short_play" : "explain_comic", requestBody: requestBody };
      }
      const input = responsesInput(req);
      const prompt = input.prompt || trimmed(req.prompt);
      const images = [];
      for (const image of [req.image, req.input_reference].concat(req.images || [], input.images)) {
        if (trimmed(image) && !images.includes(trimmed(image))) images.push(trimmed(image));
      }
      if (!prompt && images.length === 0) throw new Error("input is required");
      const requestBody = { model: model, prompt: prompt };
      if (images.length) requestBody.images = images;
      if (Object.prototype.hasOwnProperty.call(req, "seconds")) requestBody.duration = req.seconds;
      else if (Object.prototype.hasOwnProperty.call(req, "duration")) requestBody.duration = req.duration;
      if (Object.prototype.hasOwnProperty.call(req, "size")) requestBody.size = req.size;
      if (Object.prototype.hasOwnProperty.call(req, "metadata")) requestBody.metadata = req.metadata;
      const duration = requestBody.duration === undefined ? undefined : Number(requestBody.duration);
      validateViduCombo(model, duration, outboundResolution(requestBody, model), images.length > 0);
      return { kind: "submit", model: model, action: actionFor(requestBody), requestBody: requestBody };
    },
    renderEvents: function (ctx, task, previousState) {
      const status = String(task.status || "UNKNOWN").toUpperCase();
      const value = Number(String(task.progress || "").replace("%", ""));
      const progress = Number.isFinite(value) && value >= 0 && value <= 100 ? value : null;
      const state = { status: status, progress: progress };
      if (status === "SUCCESS") {
        const text = responsesVideoText(ctx);
        const events = previousState && previousState.status === status ? [] : [{ type: "output", data: text }];
        return { events: events, state: state, done: true };
      }
      if (status === "FAILURE")
        return { events: [{ type: "error", code: "task_failed", message: task.fail_reason || "task failed" }], state: state, done: true };
      if (previousState && previousState.status === status && previousState.progress === progress) return { events: [], state: state, done: false };
      const event = { type: "progress", message: status.toLowerCase() };
      if (progress !== null) event.progress = progress;
      return { events: [event], state: state, done: false };
    },
    renderFinal: function (ctx, _task) {
      return {
        output: [
          {
            type: "message",
            status: "completed",
            role: "assistant",
            content: [{ type: "output_text", text: responsesVideoText(ctx), annotations: [], logprobs: [] }],
          },
        ],
        metadata: isCreditPricedSolution(ctx.upstreamModel || ctx.model) ? {} : { vendor: "vidu" },
      };
    },
  },
};

const legacyRenderers = {
  openai_video: function (task) {
    const statusMap = { NOT_START: "queued", SUBMITTED: "queued", QUEUED: "queued", IN_PROGRESS: "in_progress", SUCCESS: "completed", FAILURE: "failed" };
    const output = {
      id: task.task_id,
      object: "video",
      model: "",
      status: statusMap[task.status] || "unknown",
      progress: Number(String(task.progress || "0").replace("%", "")),
      created_at: task.created_at,
    };
    if (task.updated_at) output.completed_at = task.updated_at;
    if (task.data && task.data.state === "failed" && task.data.err_code) output.error = { message: task.data.err_code, code: task.data.err_code };
    return output;
  },
};

protocols.openai_video = {
  decodeRequest: function (ctx) {
    if (!ctx.body || (ctx.body.kind !== "json" && ctx.body.kind !== "multipart")) throw new Error("JSON or multipart body required");
    let req;
    let hasInputReferenceFile = false;
    if (ctx.body.kind === "json") {
      if (!ctx.body.value || Array.isArray(ctx.body.value)) throw new Error("JSON object required");
      req = Object.assign({}, ctx.body.value);
    } else {
      const first = function (name) {
        const values = (ctx.body.fields || {})[name] || [];
        if (values.length > 1) throw new Error(name + " must be provided once");
        return values[0];
      };
      req = {};
      const fields = ctx.body.fields || {};
      for (const name of Object.keys(fields)) {
        req[name] = first(name);
      }
      for (const file of ctx.body.files || []) {
        if (file.field !== "input_reference") throw new Error("unexpected file field: " + file.field);
        if (hasInputReferenceFile) throw new Error("input_reference must be provided once");
        hasInputReferenceFile = true;
      }
      if (req.metadata !== undefined) {
        let parsed;
        try {
          parsed = JSON.parse(req.metadata);
        } catch (e) {
          throw new Error("metadata must be a JSON object string");
        }
        if (!parsed || typeof parsed !== "object" || Array.isArray(parsed)) throw new Error("metadata must be a JSON object string");
        req.metadata = parsed;
      }
      if (req.seconds !== undefined) req.seconds = Number(req.seconds);
      else if (req.duration !== undefined) req.seconds = Number(req.duration);
    }
    const model = ctx.upstreamModel || ctx.model || req.model;
    if (model === Q4_MODEL) {
      if (hasInputReferenceFile) throw new Error("use an image URL or data URI for Q4");
      if (ctx.body.kind === "multipart") {
        for (const key of ["duration", "images", "sounds", "audio", "is_rec", "seed", "watermark", "wm_position"]) {
          if (req[key] !== undefined) req[key] = JSON.parse(req[key]);
        }
      }
      return decodeQ4(ctx, req, ctx.model || model);
    }
    if (isAdvertising(model)) {
      if (ctx.body.kind === "multipart") {
        if (hasInputReferenceFile) throw new Error("ads accept URL references only");
        for (const field of ["duration", "wm_position", "images", "video_urls", "creative", "watermark", "bgm"]) {
          if (req[field] === undefined || (field === "images" && !req.images.startsWith("["))) continue;
          req[field] = JSON.parse(req[field]);
        }
      }
      const built = advertisingRequest(ctx, req, model);
      return { kind: "submit", model: ctx.model || model, action: built.action, requestBody: req };
    }
    if (isNarrativeDrama(model)) {
      req.model = ctx.model || model;
      narrativeDramaRequest({ baseUrl: "", apiKey: "" }, req, model);
      return { kind: "submit", model: req.model, action: model === "agent-short-play-1.0" ? "short_play" : "explain_comic", requestBody: req };
    }
    if (isAgentMv(model)) {
      delete req.audio_seconds;
      if (ctx.body.kind === "multipart" && (req.lip_sync === "true" || req.lip_sync === "false")) {
        req.lip_sync = req.lip_sync === "true";
      }
      if (hasInputReferenceFile) req.images = [{ __fileRef: "request_file:input_reference", encoding: "dataUrl", maxBytes: 15728640 }];
      req.model = ctx.model || model;
      agentMvRequest({ baseUrl: "", apiKey: "" }, req, model);
      return {
        kind: "submit",
        model: req.model,
        action: model === "agent-mv-2.0" ? "premium_mv" : "one_click_mv",
        requestBody: req,
      };
    }
    if (isViduOneClick(model)) {
      req.model = ctx.model || model;
      oneClickRequest({ baseUrl: "", apiKey: "" }, req, model);
      return {
        kind: "submit",
        model: req.model,
        action: model === "agent-video-replicate-1.0" ? "trending_replicate" : "general_film",
        requestBody: req,
      };
    }
    const seconds = req.seconds === undefined ? req.duration : req.seconds;
    if (seconds !== undefined) req.duration = Number(seconds);
    else req.duration = defaultDuration(model);
    if (hasInputReferenceFile) {
      req.images = [{ __fileRef: "request_file:input_reference", encoding: "dataUrl", maxBytes: 15728640 }];
    } else {
      const image = trimmed(req.input_reference || req.image);
      if (image && (!Array.isArray(req.images) || req.images.length === 0)) req.images = [image];
    }
    req.resolution = outboundResolution(req, model);
    const hasImages = hasViduImages(req, hasInputReferenceFile);
    validateViduCombo(model, req.duration, req.resolution, hasImages);
    return {
      kind: "submit",
      model: ctx.model,
      action: actionFor(req),
      requestBody: Object.assign({}, req, { model: ctx.model }),
    };
  },
  render: function (ctx, task) {
    return legacyRenderers.openai_video(task);
  },
};
