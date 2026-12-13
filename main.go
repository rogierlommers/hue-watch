package main

import (
	"os"
	"time"

	"github.com/amimof/huego"
	"github.com/sirupsen/logrus"
)

type sensorState struct {
	ID       int
	presence bool
}

// bridge is the Hue bridge client; the API key is read from HUE_API_KEY in main
var bridge *huego.Bridge

// savedState contains in-memory state of all sensors
var savedState = make(map[int]sensorState)

func main() {
	logrus.SetLevel(logrus.DebugLevel)

	apiKey := os.Getenv("HUE_API_KEY")
	if apiKey == "" {
		logrus.Fatal("HUE_API_KEY environment variable is not set")
	}
	bridge = huego.New("192.168.1.7", apiKey)

	if err := showLights(); err != nil {
		logrus.Error(err)
	}

	for {
		sensors, err := bridge.GetSensors()
		if err != nil {
			logrus.Errorf("bridge: %v", err)
		} else {
			checkChanges(savedState, sensors)
		}
		time.Sleep(1 * time.Second)
	}

}

func alertLight(sensor huego.Sensor) {

	if sensor.ID == 12 {
		light, err := bridge.GetLight(3)
		if err != nil {
			logrus.Errorf("get light 3: %v", err)
			return
		}
		if light.State == nil {
			logrus.Error("get light 3: bridge returned no state")
			return
		}

		lightState := huego.State{Alert: "select", On: light.IsOn()}
		if _, err := bridge.SetLightState(3, lightState); err != nil {
			logrus.Errorf("set light 3 state: %v", err)
		}
	}

}

func checkChanges(savedState map[int]sensorState, sensors []huego.Sensor) {

	for _, sensor := range sensors {
		if sensor.Type != "ZLLPresence" {
			continue
		}

		presence, ok := sensor.State["presence"].(bool)
		if !ok {
			logrus.Debugf("sensor %q (ID %d) has no presence value, skipping", sensor.Name, sensor.ID)
			continue
		}

		previous, exists := savedState[sensor.ID]
		if !exists {
			logrus.Infof("found sensor %q, saving as ID %d", sensor.Name, sensor.ID)
			savedState[sensor.ID] = sensorState{ID: sensor.ID, presence: presence}
			continue
		}

		if previous.presence != presence {
			logrus.Debugf("change detected for sensor %q --> %v", sensor.Name, presence)
			if presence {
				alertLight(sensor)
			}
			savedState[sensor.ID] = sensorState{ID: sensor.ID, presence: presence}
		}
	}
}

func showLights() error {
	lights, err := bridge.GetLights()
	if err != nil {
		return err
	}

	for _, light := range lights {
		logrus.Debugf("lamp detected: %q (id: %d, turned on: %v)", light.Name, light.ID, light.IsOn())
	}

	return nil
}
