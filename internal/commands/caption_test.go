package commands

import "testing"

func TestGenerateCaption(t *testing.T) {
	cases := []struct {
		desc    string
		caption string
		want    string
	}{
		{
			desc:    "single",
			caption: "AAA-001 Alpha Title  #ActressX  #StudioOne  tag/alt",
			want:    "AAA-001 Alpha Title ActressX StudioOne tag_alt",
		},
		{
			desc:    "repeated word in title is preserved",
			caption: "CCC-003 Repeat Repeat Show  #ActressY  #StudioThree  plain/alt",
			want:    "CCC-003 Repeat Repeat Show ActressY StudioThree plain_alt",
		},
		{
			desc: "double code keeps distinct fields and drops repeated ones",
			caption: "AAA-001 Alpha Title  #ActressX  #StudioOne  plain/alt\n" +
				"BBB-002 Beta Title  #ActressX  #StudioTwo  plain/alt",
			want: "AAA-001 Alpha Title StudioOne BBB-002 Beta Title ActressX StudioTwo plain_alt",
		},
		{
			desc:    "empty caption",
			caption: "   ",
			want:    "",
		},
	}
	for _, tc := range cases {
		if got := generateCaption(tc.caption); got != tc.want {
			t.Errorf("%s:\n got=%q\nwant=%q", tc.desc, got, tc.want)
		}
	}
}
