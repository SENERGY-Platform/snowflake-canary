/*
 * Copyright (c) 2023 InfAI (CC SES)
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *    http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package configuration

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"reflect"
	"regexp"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	struct_logger "github.com/SENERGY-Platform/go-service-base/struct-logger"
)

type Config struct {
	ServerPort string `json:"server_port"`

	GuaranteeChangeAfter string `json:"guarantee_change_after"`

	AuthEndpoint string `json:"auth_endpoint"`
	AuthClientId string `json:"auth_client_id" config:"secret"`
	AuthUsername string `json:"auth_username" config:"secret"`
	AuthPassword string `json:"auth_password" config:"secret"`

	DeviceManagerUrl       string `json:"device_manager_url"`
	DeviceRepositoryUrl    string `json:"device_repository_url"`
	ConnectorMqttBrokerUrl string `json:"connector_mqtt_broker_url"`
	LastValueQueryUrl      string `json:"last_value_query_url"`
	NotificationUrl        string `json:"notification_url"`
	AutomationEngineUrl    string `json:"automation_engine_url"`

	CanaryDeviceClassId string `json:"canary_device_class_id"`

	CanaryCmdFunctionId       string `json:"canary_cmd_function_id"`
	CanaryCmdCharacteristicId string `json:"canary_cmd_characteristic_id"`
	CanaryCmdValueType        string `json:"canary_cmd_value_type"`

	CanaryCmdFunctionId2                   string      `json:"canary_cmd_function_id_2"`
	CanaryCmdCharacteristicId2             string      `json:"canary_cmd_characteristic_id_2"`
	CanaryCmdValueType2                    string      `json:"canary_cmd_value_type_2"`
	CanaryCmdCharacteristicId2DefaultValue interface{} `json:"canary_cmd_characteristic_id_2_default_value"`

	CanarySensorFunctionId       string `json:"canary_sensor_function_id"`
	CanarySensorCharacteristicId string `json:"canary_sensor_characteristic_id"`
	CanarySensorValueType        string `json:"canary_sensor_value_type"`
	CanarySensorAspectId         string `json:"canary_sensor_aspect_id"`

	CanarySensorFunctionId2       string `json:"canary_sensor_function_id_2"`
	CanarySensorCharacteristicId2 string `json:"canary_sensor_characteristic_id_2"`
	CanarySensorValueType2        string `json:"canary_sensor_value_type_2"`
	CanarySensorAspectId2         string `json:"canary_sensor_aspect_id_2"`

	CanaryProtocolId           string `json:"canary_protocol_id"`
	CanaryProtocolSegmentId    string `json:"canary_protocol_segment_id"`
	CanaryProtocolSegmentId2   string `json:"canary_protocol_segment_id_2"`
	CanaryProtocolSegmentName  string `json:"canary_protocol_segment_name"`
	CanaryProtocolSegmentName2 string `json:"canary_protocol_segment_name_2"`

	CanaryHubName string `json:"canary_hub_name"`

	TopicsWithOwner bool `json:"topics_with_owner"`

	UseCert          bool   `json:"use_cert"`
	CertAuthorityUrl string `json:"cert_authority_url"`
	CertKeyFilePath  string `json:"cert_key_file_path"`
	CertFilePath     string `json:"cert_file_path"`
	CertExpTime      string `json:"cert_exp_time"`
	CertRenewBefore  string `json:"cert_renew_before"`

	//WaitForClusterRouting is waited before the service starts, so that cluster routing and DNS can settle;
	//a duration string like "5s". Empty or "-" starts at once.
	WaitForClusterRouting string `json:"wait_for_cluster_routing"`

	LogLevel string       `json:"log_level"`
	logger   *slog.Logger `json:"-"`
}

// loads config from json in location and used environment variables (e.g KafkaUrl --> KAFKA_URL)
func Load(location string) (config Config, err error) {
	file, err := os.Open(location)
	if err != nil {
		return config, err
	}
	err = json.NewDecoder(file).Decode(&config)
	if err != nil {
		return config, err
	}
	handleEnvironmentVars(&config)
	return config, nil
}

var camel = regexp.MustCompile("(^[^A-Z]*|[A-Z]*)([A-Z][^A-Z]+|$)")

func fieldNameToEnvName(s string) string {
	var a []string
	for _, sub := range camel.FindAllStringSubmatch(s, -1) {
		if sub[1] != "" {
			a = append(a, sub[1])
		}
		if sub[2] != "" {
			a = append(a, sub[2])
		}
	}
	return strings.ToUpper(strings.Join(a, "_"))
}

// preparations for docker
func handleEnvironmentVars(config *Config) {
	configValue := reflect.Indirect(reflect.ValueOf(config))
	configType := configValue.Type()
	for index := 0; index < configType.NumField(); index++ {
		fieldName := configType.Field(index).Name
		fieldConfig := configType.Field(index).Tag.Get("config")
		envName := fieldNameToEnvName(fieldName)
		envValue := os.Getenv(envName)
		if envValue != "" {
			if !strings.Contains(fieldConfig, "secret") {
				fmt.Println("use environment variable: ", envName, " = ", envValue)
			}
			if configValue.FieldByName(fieldName).Kind() == reflect.Int64 || configValue.FieldByName(fieldName).Kind() == reflect.Int {
				i, _ := strconv.ParseInt(envValue, 10, 64)
				configValue.FieldByName(fieldName).SetInt(i)
			}
			if configValue.FieldByName(fieldName).Kind() == reflect.String {
				configValue.FieldByName(fieldName).SetString(envValue)
			}
			if configValue.FieldByName(fieldName).Kind() == reflect.Bool {
				b, _ := strconv.ParseBool(envValue)
				configValue.FieldByName(fieldName).SetBool(b)
			}
			if configValue.FieldByName(fieldName).Kind() == reflect.Float64 {
				f, _ := strconv.ParseFloat(envValue, 64)
				configValue.FieldByName(fieldName).SetFloat(f)
			}
			if configValue.FieldByName(fieldName).Kind() == reflect.Slice {
				val := []string{}
				for _, element := range strings.Split(envValue, ",") {
					val = append(val, strings.TrimSpace(element))
				}
				configValue.FieldByName(fieldName).Set(reflect.ValueOf(val))
			}
			if configValue.FieldByName(fieldName).Kind() == reflect.Map {
				value := map[string]string{}
				for _, element := range strings.Split(envValue, ",") {
					keyVal := strings.Split(element, ":")
					key := strings.TrimSpace(keyVal[0])
					val := strings.TrimSpace(keyVal[1])
					value[key] = val
				}
				configValue.FieldByName(fieldName).Set(reflect.ValueOf(value))
			}
		}
	}
}

func (this *Config) GetLogger() *slog.Logger {
	if this.logger == nil {
		info, ok := debug.ReadBuildInfo()
		project := ""
		org := ""
		if ok {
			if parts := strings.Split(info.Main.Path, "/"); len(parts) > 2 {
				project = strings.Join(parts[2:], "/")
				org = strings.Join(parts[:2], "/")
			}
		}
		this.logger = struct_logger.New(
			struct_logger.Config{
				Handler:    struct_logger.JsonHandlerSelector,
				Level:      this.LogLevel,
				TimeFormat: time.RFC3339Nano,
				TimeUtc:    true,
				AddMeta:    true,
			},
			os.Stdout,
			org,
			project,
		)
		slog.SetDefault(this.logger)
		slog.SetLogLoggerLevel(slog.LevelInfo)
	}
	return this.logger
}
