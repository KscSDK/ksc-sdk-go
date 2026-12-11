package main

import (
	"encoding/json"
	"fmt"
	"github.com/KscSDK/ksc-sdk-go/ksc"
	"github.com/KscSDK/ksc-sdk-go/ksc/utils"
	"github.com/KscSDK/ksc-sdk-go/service/pdnsv3"
)

func main() {
	ak := "***"
	sk := "***"
	region := "***"
	svc := pdnsv3.SdkNew(ksc.NewClient(ak, sk), &ksc.Config{Region: &region}, &utils.UrlInfo{
		UseSSL: true,
	})

	var resp *map[string]interface{}
	var err error

	//	****************************************创建解析记录(CreateZoneRecord)***************************************************
	// 该接口以 JSON body 提交，map 的 key 原样作为 JSON 字段名（不做大小写转换），
	// 需使用接口约定的字段名。Create/Delete 会变更资源，确认参数无误后再启用调用。
	createZoneRecord := make(map[string]interface{})
	createZoneRecord["ZoneId"] = "a63b7638-c82c-455f-895c-4361e75130ce"
	createZoneRecord["Type"] = "SRV"
	createZoneRecord["RecordName"] = "sdk-srv"
	createZoneRecord["RecordValue"] = "1.1.1.2"
	createZoneRecord["RecordTtl"] = 100
	createZoneRecord["Priority"] = 200
	createZoneRecord["Weight"] = 100
	createZoneRecord["Port"] = 100

	resp, err = svc.CreateZoneRecord(&createZoneRecord)
	if err != nil {
		fmt.Println("error:", err.Error())
	}
	if resp != nil {
		str, _ := json.Marshal(&resp)
		fmt.Printf("%+v\n", string(str))
	}

	//	****************************************查询解析记录(DescribeZoneRecord)***************************************************
	describeZoneRecord := make(map[string]interface{})
	describeZoneRecord["ZoneId"] = "a63b7638-c82c-455f-895c-4361e75130ce"

	resp, err = svc.DescribeZoneRecord(&describeZoneRecord)
	if err != nil {
		fmt.Println("error:", err.Error())
	}
	if resp != nil {
		str, _ := json.Marshal(&resp)
		fmt.Printf("%+v\n", string(str))
	}

	//	****************************************修改解析记录(ModifyZoneRecord)***************************************************
	// 该接口以 JSON body 提交，map 的 key 原样作为 JSON 字段名（不做大小写转换），
	// 需使用接口约定的字段名。
	modifyZoneRecord := make(map[string]interface{})
	modifyZoneRecord["ZoneId"] = "a63b7638-c82c-455f-895c-4361e75130ce"
	modifyZoneRecord["RecordId"] = "f9ef2272-7076-447e-b32f-ccdc5543acad"
	modifyZoneRecord["RecordName"] = "www"
	modifyZoneRecord["RecordValue"] = "1.1.1.2"
	modifyZoneRecord["RecordTtl"] = 600

	resp, err = svc.ModifyZoneRecord(&modifyZoneRecord)
	if err != nil {
		fmt.Println("error:", err.Error())
	}
	if resp != nil {
		str, _ := json.Marshal(&resp)
		fmt.Printf("%+v\n", string(str))
	}

	//	****************************************删除解析记录(DeleteZoneRecord)***************************************************
	// Delete 会变更资源，确认参数无误后再启用调用。
	deleteZoneRecord := make(map[string]interface{})
	deleteZoneRecord["ZoneId"] = "a63b7638-c82c-455f-895c-4361e75130ce"
	deleteZoneRecord["RecordId"] = "f9ef2272-7076-447e-b32f-ccdc5543acad"

	resp, err = svc.DeleteZoneRecord(&deleteZoneRecord)
	if err != nil {
		fmt.Println("error:", err.Error())
	}
	if resp != nil {
		str, _ := json.Marshal(&resp)
		fmt.Printf("%+v\n", string(str))
	}

	//	****************************************修改解析记录集(ModifyZoneRecords)***************************************************
	// 该接口以 JSON body 提交，map 的 key 原样作为 JSON 字段名（不做大小写转换），
	// 故需使用接口约定的 camelCase 字段：zoneId、recordId、recordTtl、recordDataSet。
	modifyZoneRecords := make(map[string]interface{})
	modifyZoneRecords["ZoneId"] = "a63b7638-c82c-455f-895c-4361e75130ce"
	modifyZoneRecords["RecordId"] = "f9ef2272-7076-447e-b32f-ccdc5543acad"
	modifyZoneRecords["RecordTtl"] = 500

	recordDataSet := []map[string]interface{}{
		{
			"RecordValue": "1.1.1.5",
			"Priority":    0,
			"Weight":      0,
			"Port":        0,
		},
	}
	modifyZoneRecords["RecordDataSet"] = recordDataSet

	resp, err = svc.ModifyZoneRecords(&modifyZoneRecords)
	if err != nil {
		fmt.Println("error:", err.Error())
	}
	if resp != nil {
		str, _ := json.Marshal(&resp)
		fmt.Printf("%+v\n", string(str))
	}

}
