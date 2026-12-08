package plugins_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAlibabaHappyWanEntrypoints(t *testing.T) {
	plugin := newAlibabaPlugin(t)
	for _, name := range []string{"happywan", "happywan-prime"} {
		schema, _ := plugin.Meta.UsageForModel(name)
		require.Equal(t, "second", schema["input_video_seconds"].Unit)
		require.Equal(t, "second", schema["seconds"].Unit)
		require.Equal(t, []string{"480P", "720P", "1080P"}, schema["resolution"].Enum)
		for _, entry := range []string{"native", "openai_video", "openai_responses"} {
			t.Run(name+"/"+entry, func(t *testing.T) {
				clip := []any{map[string]any{"type": "reference_video", "url": "https://cdn.example/clip.mp4"}}
				req := map[string]any{"model": name, "media": clip, "reference_task_type": "edit", "return_last_frame": true, "output_format": "mov"}
				root, path := "protocols", []string{entry, "decodeRequest"}
				if entry == "native" {
					root, path = "native", []string{"createVideoTask"}
					req = map[string]any{"model": name, "input": map[string]any{"media": clip}, "parameters": map[string]any{"reference_task_type": "edit", "duration": -1, "return_last_frame": true, "output_format": "mov"}}
				}
				decoded, err := plugin.Engine.CallPath(t.Context(), root, path, map[string]any{"model": name, "body": map[string]any{"kind": "json", "value": req}})
				require.NoError(t, err)
				request := alibabaObject(t, decoded)["requestBody"].(map[string]any)
				body, facts, url := submitAlibabaRequest(t, plugin, name, request)
				assert.Contains(t, url, "/api/v1/services/aigc/video-generation/video-synthesis")
				assert.Equal(t, clip, body["input"].(map[string]any)["media"])
				assert.Equal(t, map[string]any{"ratio": "adaptive", "duration": float64(-1), "resolution": "1080P", "reference_task_type": "edit", "output_format": "mov", "return_last_frame": true}, body["parameters"])
				assert.Equal(t, map[string]any{"seconds": float64(45), "input_video_seconds": float64(45), "resolution": "1080P"}, facts)
			})
		}
	}
	body, facts, _ := submitAlibabaRequest(t, plugin, "happywan", map[string]any{"model": "my-alias", "last_frame_url": "https://cdn.example/last.jpg", "seconds": 2, "size": "992x432"})
	assert.Equal(t, "happywan", body["model"])
	assert.Equal(t, []any{map[string]any{"type": "last_frame", "url": "https://cdn.example/last.jpg"}}, body["input"].(map[string]any)["media"])
	assert.Equal(t, "21:9", body["parameters"].(map[string]any)["ratio"])
	assert.Equal(t, map[string]any{"seconds": float64(2), "input_video_seconds": float64(0), "resolution": "480P"}, facts)
}

func TestAlibabaHappyWanValidation(t *testing.T) {
	plugin := newAlibabaPlugin(t)
	type media = map[string]any
	video := media{"type": "reference_video", "url": "https://cdn.example/v.mp4"}
	image := media{"type": "reference_image", "url": "https://cdn.example/i.jpg"}
	audio := media{"type": "reference_audio", "url": "https://cdn.example/a.mp3"}
	all := make([]media, 0, 70)
	for i := 0; i < 50; i++ {
		all = append(all, image)
		if i < 10 {
			all = append(all, video, audio)
		}
	}
	check := func(request map[string]any) error {
		_, err := plugin.Engine.Call(t.Context(), "buildSubmitRequest", map[string]any{"upstreamModel": "happywan-prime", "requestBody": request})
		return err
	}
	require.NoError(t, check(map[string]any{"media": all, "reference_task_type": "reference", "duration": 45}))
	for _, req := range []map[string]any{
		{"media": append(all, image)}, {"media": append(all, video)}, {"media": append(all, audio)},
		{"prompt": "cat", "metadata": map[string]any{"parameters": map[string]any{"duration": 46}}},
		{"media": []media{video}, "reference_task_type": "edit", "seconds": 5},
		{"media": []media{image}, "reference_task_type": "edit"},
		{"media": []media{video, audio}, "reference_task_type": "extend"},
		{"media": []media{video}, "reference_task_type": "extend", "ratio": "16:9"},
		{"media": []media{video, {"type": "last_frame", "url": "end.jpg"}}},
		{"media": []media{{"type": "file", "url": "some.txt"}}},
	} {
		require.Error(t, check(req))
	}
}

func TestAlibabaHappyWanAsyncResult(t *testing.T) {
	plugin := newAlibabaPlugin(t)
	ctx := map[string]any{"upstreamModel": "happywan", "baseUrl": "https://workspace.cn-beijing.maas.aliyuncs.com", "taskId": "vendor-task"}
	query, err := plugin.Engine.Call(t.Context(), "buildQueryRequest", ctx)
	require.NoError(t, err)
	assert.Equal(t, "https://workspace.cn-beijing.maas.aliyuncs.com/api/v1/tasks/vendor-task", alibabaObject(t, query)["url"])
	result := map[string]any{"output": map[string]any{"task_status": "SUCCEEDED", "video_url": "https://cdn.example/video.mov", "last_frame_url": "https://cdn.example/last.jpg"}}
	task := map[string]any{"status": "SUCCESS", "data": result}
	artifacts, err := plugin.Engine.Call(t.Context(), "listArtifacts", task)
	require.NoError(t, err)
	assert.Equal(t, []any{map[string]any{"type": "video", "key": "video"}, map[string]any{"type": "image", "key": "last-frame"}}, artifacts)
	task["clientRequest"] = map[string]any{"method": "GET"}
	task["artifactKey"] = "last-frame"
	content, err := plugin.Engine.Call(t.Context(), "buildContentRequest", task)
	require.NoError(t, err)
	assert.Equal(t, "https://cdn.example/last.jpg", alibabaObject(t, content)["url"])
}
