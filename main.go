package main

import (
	"fmt"
	"time"

	"github.com/andreykaipov/goobs"
	"github.com/andreykaipov/goobs/api/requests/inputs"
	"github.com/andreykaipov/goobs/api/requests/sceneitems"
	"github.com/andreykaipov/goobs/api/typedefs"
)

func main() {
	client, err := goobs.New("192.168.33.204:4455", goobs.WithPassword("8Hiyl4CHOTwARMhQ"))
	if err != nil {
		panic(err)
	}
	defer client.Disconnect()

	fmt.Printf("✅ OBS WebSocketに正常に接続しました。\n\n")
	sceneName := "Sample Scene" // OBSにこの名前のシーンを事前に作成しておくこと
	// 作成するテキストソースの名前
	sourceName := "MyDynamicText"
	// text sourceの指定。これはsceneをexportしたjsonファイルから確認できる
	// もしくは以下のコード中にある設定取得の実装を確認してください

	// 注意しないといけないのは、settingsで設定できる項目が多いが、Kindなどsettingsで指定できない項目もあること
	// 内部settingsはそのまま適用されるので、項目が仮に設定されているように見えていても、実際に反映されていない場合、その可能性を睨んでください。
	textInputKind := "text_ft2_source_v2"
	// 1. テキストソースを新規作成する (Create)
	// -----------------------------------------------------------------
	fmt.Println("1. テキストソースを新規作成します...")
	createInputParams := &inputs.CreateInputParams{
		SceneName: &sceneName,
		InputName: &sourceName,
		InputKind: &textInputKind,
		InputSettings: map[string]interface{}{
			"text": "Hello OBS from Go!",
			// ちなみにここら辺の設定もexportしたjsonから確認していたりする
			"font": map[string]interface{}{
				"face":  "Hiragino Sans",
				"style": "W3",
				"size":  256,
				"flags": 0,
			},
		},
	}
	_, err = client.Inputs.CreateInput(createInputParams)
	if err != nil {
		// すでに存在する場合もエラーになるため、ここでは処理を続行
		fmt.Printf("⚠️  ソースの作成中にエラーが発生しました（すでに存在する可能性があります）: %v\n", err)
	} else {
		fmt.Printf("   -> ソース '%s' をシーン '%s' に作成しました。\n", sourceName, sceneName)
	}
	time.Sleep(1 * time.Second) // OBS側での描画を待つ

	// 2. テキストソースの内容を編集する (Edit)
	// -----------------------------------------------------------------
	fmt.Println("\n2. テキストソースの内容を編集します...")
	setInputSettingsParams := &inputs.SetInputSettingsParams{
		InputName: &sourceName,
		InputSettings: map[string]interface{}{
			"text": "テキストを更新しました！\n" + time.Now().Format("2006-01-02 15:04:05"),
		},
	}
	_, err = client.Inputs.SetInputSettings(setInputSettingsParams)
	if err != nil {
		panic(err)
	}
	fmt.Printf("   -> ソース '%s' のテキストを更新しました。\n", sourceName)
	time.Sleep(1 * time.Second)

	// 3. テキストソースを移動・変形する (Move/Transform)
	// -----------------------------------------------------------------
	fmt.Println("\n3. テキストソースを移動・変形します...")

	// 移動や変形には、ソース名ではなく「SceneItemId」が必要
	// まずはシーン名とソース名からIDを取得する
	getItemIdParams := &sceneitems.GetSceneItemIdParams{
		SceneName:  &sceneName,
		SourceName: &sourceName,
	}
	resp, err := client.SceneItems.GetSceneItemId(getItemIdParams)
	if err != nil {
		panic(err)
	}
	sceneItemId := resp.SceneItemId
	fmt.Printf("   -> ソース '%s' の SceneItemID は %d であることを確認しました。\n", sourceName, sceneItemId)

	// 取得したIDを使って、位置やスケール情報を設定する
	setTransformParams := &sceneitems.SetSceneItemTransformParams{
		SceneName:   &sceneName,
		SceneItemId: &sceneItemId,
		SceneItemTransform: &typedefs.SceneItemTransform{
			Alignment:       5,
			BoundsAlignment: 0,
			BoundsType:      "OBS_BOUNDS_NONE",
			BoundsWidth:     1.0,
			BoundsHeight:    1.0,
			CropToBounds:    false,
			CropBottom:      0,
			CropLeft:        0,
			CropRight:       0,
			CropTop:         0,
			Height:          244.0,
			PositionX:       20.0,
			PositionY:       50.0,
			Rotation:        45.0,
			ScaleX:          1.0,
			ScaleY:          1.0,
			SourceHeight:    244.0,
			SourceWidth:     1364.0,
			Width:           1364.0,
		},
	}
	_, err = client.SceneItems.SetSceneItemTransform(setTransformParams)
	if err != nil {
		panic(err)
	}

	// inputの設定情報を確認する
	res, err := client.Inputs.GetInputSettings(&inputs.GetInputSettingsParams{
		InputName: &sourceName,
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("   -> ソース '%s' の設定を取得しました: %+v\n", sourceName, res.InputSettings)

	// scene itemを移動したいときに確認する
	res2, err := client.SceneItems.GetSceneItemTransform(&sceneitems.GetSceneItemTransformParams{
		SceneName:   &sceneName,
		SceneItemId: &sceneItemId,
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("   -> ソース '%s' の変形情報を取得しました: %+v\n", sourceName, res2.SceneItemTransform)
	time.Sleep(20 * time.Second)

	_, err = client.SceneItems.RemoveSceneItem(&sceneitems.RemoveSceneItemParams{
		SceneName:   &sceneName,
		SceneItemId: &sceneItemId,
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("   -> ソース '%s' の位置とスケールを変更しました。\n", sourceName)
	fmt.Println("\n✅ すべての操作が完了しました。")
}
