package athenahealth

import (
	"context"
	"net/url"
	"strconv"
)

type ListTopInsurancePackagesOptions struct {
	// DepartmentID limits the ranking to patients of that department's provider group. Packages do not belong
	// to a department, so the same ones often appear for several.
	DepartmentID string

	Pagination *PaginationOptions
}

// TopInsurancePackage is an insurance package the practice uses often (over 0.5%, up to 100 packages).
type TopInsurancePackage struct {
	Address                  string       `json:"address"`
	Address2                 string       `json:"address2"`
	City                     string       `json:"city"`
	InsurancePackageID       NumberString `json:"insurancepackageid"`
	InsuranceProductTypeName string       `json:"insuranceproducttypename"`
	Name                     string       `json:"name"`
	Percentage               NumberString `json:"percentage"`
	Phone                    string       `json:"phone"`
	Ranking                  NumberString `json:"ranking"`
	State                    string       `json:"state"`
	Zip                      string       `json:"zip"`
}

type listTopInsurancePackagesResponse struct {
	InsurancePackages []*TopInsurancePackage `json:"insurancepackages"`
	PaginationResponse
}

type ListTopInsurancePackagesResult struct {
	InsurancePackages []*TopInsurancePackage
	Pagination        *PaginationResult
}

// ListTopInsurancePackages lists the insurance packages the practice uses most.
// GET /v1/{practiceid}/misc/topinsurancepackages
// https://docs.athenahealth.com/api/api-ref/top-insurance-packages-reference#Get-list-of-top-insurance-packages
func (h *HTTPClient) ListTopInsurancePackages(ctx context.Context, opts *ListTopInsurancePackagesOptions) (*ListTopInsurancePackagesResult, error) {
	out := &listTopInsurancePackagesResponse{}

	q := url.Values{}

	if opts != nil {
		if opts.DepartmentID != "" {
			q.Set("departmentid", opts.DepartmentID)
		}

		addPagination(q, opts.Pagination)
	}

	_, err := h.Get(ctx, "/misc/topinsurancepackages", q, out)
	if err != nil {
		return nil, err
	}

	return &ListTopInsurancePackagesResult{
		InsurancePackages: out.InsurancePackages,
		Pagination:        makePaginationResult(out.Next, out.Previous, out.TotalCount),
	}, nil
}

type SearchInsurancePackagesOptions struct {
	// InsurancePlanName is the name of the insurer. Required by athena, with MemberID.
	InsurancePlanName string
	MemberID          string

	// StateOfCoverage is the two letter state the packages must cover.
	StateOfCoverage string

	Pagination *PaginationOptions
}

// InsurancePackageSearchResult is a package found by SearchInsurancePackages.
type InsurancePackageSearchResult struct {
	AddressList        []map[string]any `json:"addresslist"`
	Affiliations       []map[string]any `json:"affiliations"`
	InsurancePackageID NumberString     `json:"insurancepackageid"`
	InsurancePlanName  string           `json:"insuranceplanname"`
}

type searchInsurancePackagesResponse struct {
	Insurances []*InsurancePackageSearchResult `json:"insurances"`
	PaginationResponse
}

type SearchInsurancePackagesResult struct {
	InsurancePackages []*InsurancePackageSearchResult
	Pagination        *PaginationResult
}

// SearchInsurancePackages searches athena's standard insurance packages. Without a limit athena returns 15.
// GET /v1/{practiceid}/insurancepackages
// https://docs.athenahealth.com/api/api-ref/insurance-package
func (h *HTTPClient) SearchInsurancePackages(ctx context.Context, opts *SearchInsurancePackagesOptions) (*SearchInsurancePackagesResult, error) {
	if opts == nil {
		panic("opts is nil")
	}

	out := &searchInsurancePackagesResponse{}

	q := url.Values{}
	q.Set("insuranceplanname", opts.InsurancePlanName)
	q.Set("memberid", opts.MemberID)

	if opts.StateOfCoverage != "" {
		q.Set("stateofcoverage", opts.StateOfCoverage)
	}

	addPagination(q, opts.Pagination)

	_, err := h.Get(ctx, "/insurancepackages", q, out)
	if err != nil {
		return nil, err
	}

	return &SearchInsurancePackagesResult{
		InsurancePackages: out.Insurances,
		Pagination:        makePaginationResult(out.Next, out.Previous, out.TotalCount),
	}, nil
}

func addPagination(q url.Values, pagination *PaginationOptions) {
	if pagination == nil {
		return
	}

	if pagination.Limit > 0 {
		q.Set("limit", strconv.Itoa(pagination.Limit))
	}

	if pagination.Offset > 0 {
		q.Set("offset", strconv.Itoa(pagination.Offset))
	}
}
