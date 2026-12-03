package main

import "testing"

func TestFoodPublicDescriptionRemovesProvenanceButKeepsRestaurantDetails(t *testing.T) {
	cases := map[string]string{
		"네이버 블로그를 참고해 정리했습니다. 국밥이 대표 메뉴입니다.": "국밥이 대표 메뉴입니다.",
		"네이버 예약이 가능합니다. 매장은 2층입니다.":          "네이버 예약이 가능합니다.\n매장은 2층입니다.",
		"A.B 식당의 정식입니다.":                     "A.B 식당의 정식입니다.",
		"사진 출처: 네이버 플레이스\n주차 가능합니다.":         "주차 가능합니다.",
		"공개 자료를 바탕으로 정리했습니다.":                "",
	}
	for input, want := range cases {
		if got := foodPublicText(input); got != want {
			t.Fatalf("got %q want %q", got, want)
		}
	}
}
