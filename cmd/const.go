package cmd

const (
	OCPTargetProjectID = 6025
	OCPTargetRepoURL   = "git@gitlab.services.itc.st.sk:b2btmcz/gts-ocp.git"

	CowTargetProjectID = 6029
	CowTargetRepoURL   = "git@gitlab.services.itc.st.sk:b2btmcz/gts-cow.git"

	GitLabAPIURL = "https://gitlab.services.itc.st.sk/api/v4/"

	CowProdURL = "cowboy@app-ocp.cz.tmo:~/deploy/git/Cow.git"

	OCPProductionBranch = "production"
	CowProductionBranch = "PRODUCTION"

	OCPDeploymentKeyName = "tmcz_deployment_key"

	// branches (to be put as options)
	Experimental = "experimental"
	Demo         = "demo"
	Develop      = "develop"
	Master       = "master"
)
