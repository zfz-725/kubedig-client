// SPDX-License-Identifier: Apache-2.0
// Copyright 2022 Authors of KubeDig

// Package profile to fetch logs
package profile

import (
	"errors"
	pb "github.com/zfz-725/KubeDig/protobuf"
	"github.com/zfz-725/kubedig-client/k8s"
	klog "github.com/zfz-725/kubedig-client/log"
	log "github.com/sirupsen/logrus"
	"google.golang.org/protobuf/encoding/protojson"
)

var eventChan chan klog.EventInfo

// ErrChan to make error channels from goroutines
var ErrChan chan error

var EventChan = make(chan pb.Log)

// GetLogs to fetch logs
func GetLogs(grpc string) error {
	errCh := KdigProfileStart("system", grpc)
	var err error
	if eventChan == nil {
		log.Error("event channel not set. Did you call KdigQueueLog()?")
		return errors.New("event channel not set")
	}

	for eventChan != nil {
		select {
		case evtin := <-eventChan:
			if evtin.Type == "Log" {
				log := pb.Log{}
				err := protojson.Unmarshal(evtin.Data, &log)
				if err != nil {
					return err
				}
				EventChan <- log
			} else {
				log.Errorf("UNKNOWN EVT type %s", evtin.Type)
			}
		// }
		case err := <-errCh:
			return err
		}
	}
	return err
}

// KdigProfileStart starts observer
func KdigProfileStart(logFilter string, grpc string) <-chan error {
	ErrChan = make(chan error, 1)
	if eventChan == nil {
		eventChan = make(chan klog.EventInfo)
	}
	client, err := k8s.ConnectK8sClient()
	if err != nil {
		ErrChan <- err
	}

	go func() {
		//defer close(ErrChan)
		err = klog.StartObserver(client, klog.Options{
			LogFilter: logFilter,
			MsgPath:   "none",
			EventChan: eventChan,
			GRPC:      grpc,
		})

		select {
		case ErrChan <- err:
			log.Errorf("failed to start observer. Error=%s", err.Error())
		default:
			break
		}
	}()

	return ErrChan
}
