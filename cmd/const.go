package cmd

const (
	OCPTargetProjectID     = 6025
	OCPTargetProjectSSHURL = "git@gitlab.services.itc.st.sk:b2btmcz/gts-ocp.git"

	CowTargetProjectID     = 6029
	CowTargetProjectSSHURL = "git@gitlab.services.itc.st.sk:b2btmcz/gts-cow.git"

	GitLabAPIURL = "https://gitlab.services.itc.st.sk/api/v4/"
	CowTest1URL  = "cowboy@rztvnode404.cz.tmo:~/deploy/git/Cow.git"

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
