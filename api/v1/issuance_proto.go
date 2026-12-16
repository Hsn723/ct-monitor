//go:generate protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative filterpb/filter.proto
package v1

import (
	pb "github.com/Hsn723/ct-monitor/api/v1/filterpb"
)

// ToProto converts an Issuance to its protobuf representation.
func (i Issuance) ToProto() *pb.Issuance {
	var reason *int32
	if i.Revocation.Reason != nil {
		r := int32(*i.Revocation.Reason)
		reason = &r
	}
	pbi := &pb.Issuance{
		Id: i.ID,
		Issuer: &pb.Issuer{
			Operator: &pb.Operator{
				Name:    i.Issuer.Operator.Name,
				Website: i.Issuer.Operator.Website,
			},
			Name:         i.Issuer.Name,
			PubkeySha256: i.Issuer.PubKeySHA256,
			FriendlyName: i.Issuer.FriendlyName,
			Website:      i.Issuer.Website,
			CaaDomains:   i.Issuer.CAADomains,
		},
		Pubkey: &pb.PubKey{
			Type:      i.PubKey.Type,
			Curve:     i.PubKey.Curve,
			BitLength: int32(i.PubKey.BitLength),
		},
		Revocation: &pb.Revocation{
			Time:      i.Revocation.Time,
			Reason:    reason,
			CheckedAt: i.Revocation.CheckedAt,
		},
		NotBefore:        i.NotBefore,
		NotAfter:         i.NotAfter,
		CertDer:          i.CertDER,
		CertSha256:       i.CertSHA256,
		PubkeySha256:     i.PubKeySHA256,
		TbsSha256:        i.TBSSHA256,
		ProblemReporting: i.ProblemReporting,
		DnsNames:         i.Domains,
		Revoked:          i.Revoked,
	}
	return pbi
}

// FromProto converts a protobuf Issuance to its struct representation.
func IssuanceFromProto(pbi *pb.Issuance) Issuance {
	var reason *int
	if pbi.GetRevocation().Reason != nil {
		r := int(pbi.GetRevocation().GetReason())
		reason = &r
	}
	i := Issuance{
		ID: pbi.GetId(),
		Issuer: Issuer{
			Operator: Operator{
				Name:    pbi.GetIssuer().GetOperator().GetName(),
				Website: pbi.GetIssuer().GetOperator().GetWebsite(),
			},
			Name:         pbi.GetIssuer().GetName(),
			PubKeySHA256: pbi.GetIssuer().GetPubkeySha256(),
			FriendlyName: pbi.GetIssuer().GetFriendlyName(),
			Website:      pbi.GetIssuer().GetWebsite(),
			CAADomains:   pbi.GetIssuer().GetCaaDomains(),
		},
		PubKey: PubKey{
			Type:      pbi.GetPubkey().GetType(),
			Curve:     pbi.GetPubkey().GetCurve(),
			BitLength: int(pbi.GetPubkey().GetBitLength()),
		},
		Revocation: Revocation{
			Time:      pbi.GetRevocation().GetTime(),
			Reason:    reason,
			CheckedAt: pbi.GetRevocation().GetCheckedAt(),
		},
		NotBefore:        pbi.GetNotBefore(),
		NotAfter:         pbi.GetNotAfter(),
		CertDER:          pbi.GetCertDer(),
		CertSHA256:       pbi.GetCertSha256(),
		PubKeySHA256:     pbi.GetPubkeySha256(),
		TBSSHA256:        pbi.GetTbsSha256(),
		ProblemReporting: pbi.GetProblemReporting(),
		Domains:          pbi.GetDnsNames(),
		Revoked:          pbi.GetRevoked(),
	}
	return i
}

// IssuancesToProto converts a slice of Issuance to protobuf.
func IssuancesToProto(issuances []Issuance) []*pb.Issuance {
	res := make([]*pb.Issuance, 0, len(issuances))
	for _, i := range issuances {
		res = append(res, i.ToProto())
	}
	return res
}

// IssuancesFromProto converts a slice of protobuf Issuance to struct.
func IssuancesFromProto(pbis []*pb.Issuance) []Issuance {
	res := make([]Issuance, 0, len(pbis))
	for _, pbi := range pbis {
		res = append(res, IssuanceFromProto(pbi))
	}
	return res
}
