package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"
)

type MDContent struct {
	mdContent string
}

type ResumeDetails struct {
	Name           string                   `json:"name" yaml:"name"`
	ContactDetails CandidateContact         `json:"contact" yaml:"contact"`
	Experience     []ProfessionalExperience `json:"experience" yaml:"experience"`
	Project        Project                  `json:"project" yaml:"project"`
	Skills         TechnicalSkills          `json:"skills" yaml:"skills"`
	Education      EducationList            `json:"education" yaml:"education"`
}

type CandidateContact struct {
	MobileNo     string `json:"mobile" yaml:"mobile"`
	EmailAddress string `json:"email" yaml:"email"`
	Location     string `json:"address" yaml:"address"`
	Github       string `json:"github" yaml:"github"`
}

type ProfessionalExperience struct {
	CompanyName      string   `json:"company" yaml:"company"`
	StartMonth       string   `json:"start_month" yaml:"start_month"`
	StartYear        string   `json:"start_year" yaml:"start_year"`
	EndMonth         string   `json:"end_month" yaml:"end_month"`
	EndYear          string   `json:"end_year" yaml:"end_year"`
	CurrentlyWorking bool     `json:"currently_working" yaml:"currently_working"`
	Role             string   `json:"role" yaml:"role"`
	Location         string   `json:"location" yaml:"location"`
	Skills           []string `json:"work_experiences" yaml:"work_experiences"`
}

type Experience struct {
	CompanyName    string   `json:"company_name" yaml:"company_name"`
	Duration       string   `json:"duration" yaml:"duration"`
	ExperienceList []string `json:"experience_list" yaml:"experience_list"`
}

type Project struct {
	Project []string `json:"project_list" yaml:"project_list"`
}

type TechnicalSkills struct {
	Skills []string `json:"skill_list" yaml:"skill_list"`
}

type EducationList struct {
	List []Education `json:"education_list" yaml:"education_list"`
}

type Education struct {
	Degree      string `json:"degree" yaml:"degree"`
	Institute   string `json:"institute" yaml:"institute"`
	PassingYear string `json:"passing_year" yaml:"passing_year"`
}

type LLMRequest struct {
	Experience []Experience `json:"experience" yaml:"experience"`
	Projects   []string     `json:"projects" yaml:"projects"`
	Skills     []string     `json:"skills" yaml:"skills"`
}

type LLMResponse struct {
	Summary    string       `json:"summary" yaml:"summary"`
	Experience []Experience `json:"experience" yaml:"experience"`
}

func NewMDContent() MDContent {
	return MDContent{
		mdContent: "",
	}
}

func (md *MDContent) SetCandidateName(name string) {
	md.mdContent = md.mdContent + "#### " + name
}

func (md *MDContent) GetContentBytes() []byte {
	return []byte(md.mdContent)
}

func (md *MDContent) SetContactDetails(contact CandidateContact) {
	contactStr := contact.MobileNo + " | " + contact.EmailAddress + " | " + contact.Location
	if contact.Github != "" {
		contactStr = contactStr + " | " + "Github: " + contact.Github
	}
	md.mdContent = md.mdContent + "\n" + contactStr + "\n"
}

func (md *MDContent) SetprofessionalSummary(summary string) {
	md.mdContent = md.mdContent + "\n##### Professional Summary" + "\n" + summary + "\n"
}

func (md *MDContent) SetProfessionalExperience(exp []Experience) {
	md.mdContent = md.mdContent + "\n##### Professional Experience"
	for _, experience := range exp {
		md.mdContent = md.mdContent + "\n" + "**" + experience.CompanyName + "**" + "\n"
		md.mdContent = md.mdContent + "\n" + experience.Duration + "\n\n"
		for _, elem := range experience.ExperienceList {
			md.mdContent = md.mdContent + "-\t" + elem + "\n"
		}
	}
}

func (md *MDContent) SetProjects(project Project) {
	md.mdContent = md.mdContent + "\n" + "##### Projects" + "\n\n"
	for _, elem := range project.Project {
		md.mdContent = md.mdContent + "-\t" + elem + "\n"
	}
}

func (md *MDContent) SetTechnicalSkills(skills TechnicalSkills) {
	md.mdContent = md.mdContent + "\n" + "##### Technical Skills" + "\n\n"

	md.mdContent = md.mdContent + strings.Join(skills.Skills, ", ") + "\n"
}

func (md *MDContent) SetEducation(edu EducationList) {
	md.mdContent = md.mdContent + "\n" + "##### Education" + "\n\n"
	for _, elem := range edu.List {
		md.mdContent = md.mdContent + "-\t" + elem.Degree + " - " + elem.Institute + " (" + elem.PassingYear + ")" + "\n"
	}
}

func (rs ResumeDetails) getExperiences() []Experience {
	var exp_list []Experience
	for _, elem := range rs.Experience {
		duration := ""
		if elem.CurrentlyWorking == true {
			duration = elem.StartMonth + " " + elem.StartYear + " - Present"
		} else {
			duration = elem.StartMonth + " " + elem.StartYear + " - " + elem.EndMonth + " " + elem.EndYear
		}
		exp := Experience{
			CompanyName:    elem.CompanyName + " - " + elem.Role,
			Duration:       duration + ", " + elem.Location,
			ExperienceList: elem.Skills,
		}
		exp_list = append(exp_list, exp)
	}
	return exp_list
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	apiKey := os.Getenv("API_KEY")

	var resumeData ResumeDetails
	data, err := os.ReadFile("input.yaml")
	if err != nil {
		panic(err)
	}
	err = yaml.Unmarshal(data, &resumeData)

	allExps := resumeData.getExperiences()
	allProjects := resumeData.Project.Project
	allSkills := resumeData.Skills.Skills

	llmRequest := LLMRequest{
		Experience: allExps,
		Projects:   allProjects,
		Skills:     allSkills,
	}

	url := "https://api.groq.com/openai/v1/chat/completions"

	prompt := `
You are an expert resume writer specialized in ATS optimization.  
You will be given a JSON string with the following fields:  

- "Experience" (array of strings)  
- "Projects" (array of strings)  
- "Skills" (array of strings)  

Your task is to return **only a JSON string without any additional formatting like markdown** with the following fields:  

1. **summary**  
   - Analyze all the content from "Experience", "Projects", and "Skills".  
   - Create a concise, professional, and ATS-friendly resume summary.  
   - Highlight career achievements, technical skills, and industry expertise.  
   - Keep it in 3–5 sentences.  

2. **experience**  
   - Take each entry of "experience" from each entry of the "Experience" array.  
   - Rewrite using **strong action verbs** (Led, Optimized, Implemented, Delivered, etc.).  
   - **Quantify the results** with numbers, percentages, timeframes, or scope.  
   - If the original text lacks numbers, **infer reasonable metrics** that make the impact concrete (e.g., “increased efficiency by 20%,” “reduced processing time by 30%,” “delivered project 2 weeks early”).  
   - Return the enhanced results as an array in the following format:
	"experience": [
	{
	"company_details": exact "company_details" from input,
	"duration": exact "duration" from input
	"experience_list": enhanced experiences as an array of strings
	}
	]

### Input Example:
{
  "Experience": [
	{
	"company_details": "Company Name Pvt Ltd",
	"duration": "AUG 2021 - AUG 2121, Kolkata"
	"experience_list": [
		"worked on frontend development", "responsible for database management"
	]
	}
  "Projects": ["built an ecommerce website", "developed a chatbot for customer service"],
  "Skills": ["JavaScript", "SQL", "React", "Python"]
}

### Output Example
{
  "summary": "Results-driven software engineer with expertise in full-stack development, specializing in React, SQL, and Python. Experienced in building scalable web applications and innovative chatbots that enhance customer engagement. Proven ability to optimize database performance and deliver high-quality user experiences.",
  "experience": [
	{
	"company_details": "Company Name Pvt Ltd",
	"duration": "AUG 2021 - AUG 2121, Kolkata"
	"experience_list": [
    		"Developed responsive frontend interfaces using React, improving user engagement by 30%.",
    		"Managed and optimized SQL databases, reducing query response time by 25%."
	]
	}
  ]
}

INPUT:
`

	jsonBytes, err := json.MarshalIndent(llmRequest, "", " ")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	prompt = prompt + string(jsonBytes)
	payload := map[string]interface{}{
		"model": "llama-3.3-70b-versatile",
		"messages": []map[string]string{
			{
				"role":    "user",
				"content": prompt,
			},
		},
	}
	jsonData, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Request error:", err)
		return
	}
	defer resp.Body.Close()
	var llmResp LLMResponse
	body, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err == nil {
		if choices, ok := result["choices"].([]interface{}); ok && len(choices) > 0 {
			msg := choices[0].(map[string]interface{})["message"].(map[string]interface{})["content"].(string)
			if err := json.Unmarshal([]byte(msg), &llmResp); err != nil {
				log.Fatal("failed to unmarshal content:", err)
			}
		}
	}
	mdContent := NewMDContent()

	mdContent.SetCandidateName(resumeData.Name)

	mdContent.SetContactDetails(resumeData.ContactDetails)

	mdContent.SetprofessionalSummary(llmResp.Summary)

	mdContent.SetProfessionalExperience(llmResp.Experience)

	mdContent.SetProjects(resumeData.Project)

	mdContent.SetTechnicalSkills(resumeData.Skills)

	mdContent.SetEducation(resumeData.Education)

	err = os.WriteFile("example.md", mdContent.GetContentBytes(), 0644)
	if err != nil {
		fmt.Println("Error writing file:", err)
		return
	}

	cmd := exec.Command("pandoc", "example.md", "-o", "resume.docx")
	var out bytes.Buffer
	cmd.Stdout = &out
	err = cmd.Run()
	if err != nil {
		fmt.Printf("Error executing pandoc: %v\n", err)
		return
	} else {
		err = os.Remove("example.md")
		if err != nil {
			fmt.Println("Error deleting file:", err)
			return
		}
	}

}
