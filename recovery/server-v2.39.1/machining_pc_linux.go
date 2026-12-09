package main

import "errors"

func runMachiningPC(string) error {
	return errors.New("가공 PC 알림 전용 모드는 Windows에서 실행할 수 있습니다")
}
