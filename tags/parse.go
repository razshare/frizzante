package tags

import (
	"fmt"
	"strings"
)

func Parse(val string) (ts []string, err error) {
	if val = strings.TrimSpace(val); val == "" {
		ts = make([]string, 0)
		return
	}
	var tbl = "Aa_B_bC_cD_dE_eF_fG_gH_hI_iJ_jK_kL_lM_mN_nO_oP_pQ_qR_rS_sT_tU_uV_vW_wX_xY_yZ_z_0123456789 "
	for tag := range strings.SplitSeq(val, ",") {
		if strings.Contains(tag, " ") {
			err = fmt.Errorf("tag %s must not contain empty spaces", tag)
			return
		}
		tag = strings.TrimSpace(tag)
		for _, char := range tag {
			if !strings.Contains(tbl, string(char)) {
				err = fmt.Errorf("character %s is not allowed in tag, only english alphabet, digits from 0 to 9 and _ are allowd", string(char))
				return
			}
		}
		ts = append(ts, tag)
	}
	return
}
